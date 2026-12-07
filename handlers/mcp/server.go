package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/models"
)

type Server struct {
	store Store
}

func NewServer(store Store) *Server {
	return &Server{store: store}
}

var defaultServer = NewServer(DBStore{})

func ExtractBearerToken(authHeader string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(authHeader), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}

func Handle(r *web.Request) *web.Response {
	return defaultServer.HandleRequest(r)
}

func MethodNotAllowed(_ *web.Request) *web.Response {
	return withCORS(web.JSON(map[string]string{
		"error": "Method not allowed. Send MCP JSON-RPC 2.0 requests using POST.",
	}).WithStatus(http.StatusMethodNotAllowed).WithHeader("Allow", "POST, OPTIONS"))
}

func Preflight(_ *web.Request) *web.Response {
	return withCORS(web.NoContent())
}

func withCORS(resp *web.Response) *web.Response {
	return resp.
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Access-Control-Allow-Methods", "POST, OPTIONS").
		WithHeader("Access-Control-Allow-Headers", "Authorization, Content-Type, Mcp-Session-Id")
}

func (s *Server) HandleRequest(r *web.Request) *web.Response {
	rawToken, ok := ExtractBearerToken(r.Header.Get("Authorization"))
	if !ok {
		return withCORS(web.JSON(map[string]string{
			"error": "Missing or malformed Authorization: Bearer <token> header.",
		}).WithStatus(http.StatusUnauthorized).WithHeader("WWW-Authenticate", `Bearer realm="notecraft-mcp"`))
	}

	principal, err := s.store.AuthenticateToken(r, models.HashToken(rawToken))
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			return withCORS(web.JSON(map[string]string{
				"error": "Invalid, expired, or revoked integration token.",
			}).WithStatus(http.StatusUnauthorized).WithHeader("WWW-Authenticate", `Bearer realm="notecraft-mcp"`))
		}
		return withCORS(web.JSON(map[string]string{
			"error": "Authentication failed.",
		}).WithStatus(http.StatusInternalServerError))
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		return withCORS(web.JSON(RPCResponse{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: ErrCodeParseError, Message: "failed to read request body"},
		}).WithStatus(http.StatusBadRequest))
	}

	var req RPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return withCORS(web.JSON(RPCResponse{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: ErrCodeParseError, Message: "invalid JSON-RPC payload"},
		}).WithStatus(http.StatusBadRequest))
	}

	if req.JSONRPC != "2.0" || req.Method == "" {
		return withCORS(web.JSON(RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeInvalidRequest, Message: "jsonrpc must be '2.0' and method is required"},
		}).WithStatus(http.StatusBadRequest))
	}

	resp, status := s.Dispatch(r, principal, r.IP(), req)
	if status == http.StatusAccepted {
		return withCORS(web.NoContent().WithStatus(http.StatusAccepted))
	}
	return withCORS(web.JSON(resp).WithStatus(status))
}

func (s *Server) Dispatch(ctx context.Context, p *Principal, ip string, req RPCRequest) (RPCResponse, int) {
	switch req.Method {
	case "initialize":
		var params InitializeParams
		_ = json.Unmarshal(req.Params, &params)
		version := DefaultProtocolVersion
		if params.ProtocolVersion != "" {
			version = params.ProtocolVersion
		}
		return RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": version,
				"capabilities": map[string]any{
					"tools":     map[string]any{},
					"resources": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    ServerName,
					"version": ServerVersion,
				},
			},
		}, http.StatusOK

	case "notifications/initialized":
		return RPCResponse{}, http.StatusAccepted

	case "ping":
		return RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}, http.StatusOK

	case "tools/list":
		return RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": toolDefinitions()},
		}, http.StatusOK

	case "tools/call":
		var params ToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			return RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeInvalidParams, Message: "tool name is required"},
			}, http.StatusOK
		}
		result, rpcErr := s.callTool(ctx, p, ip, params)
		if rpcErr != nil {
			return RPCResponse{JSONRPC: "2.0", ID: req.ID, Error: rpcErr}, http.StatusOK
		}
		return RPCResponse{JSONRPC: "2.0", ID: req.ID, Result: result}, http.StatusOK

	case "resources/list":
		resList, rpcErr := s.listResources(ctx, p)
		if rpcErr != nil {
			return RPCResponse{JSONRPC: "2.0", ID: req.ID, Error: rpcErr}, http.StatusOK
		}
		return RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"resources": resList},
		}, http.StatusOK

	case "resources/read":
		var params ResourceReadParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.URI == "" {
			return RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeInvalidParams, Message: "resource uri is required"},
			}, http.StatusOK
		}
		contents, rpcErr := s.readResource(ctx, p, ip, params)
		if rpcErr != nil {
			return RPCResponse{JSONRPC: "2.0", ID: req.ID, Error: rpcErr}, http.StatusOK
		}
		return RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"contents": contents},
		}, http.StatusOK

	default:
		return RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeMethodNotFound, Message: "method not found: " + req.Method},
		}, http.StatusOK
	}
}
