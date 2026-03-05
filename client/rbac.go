package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// RBACSubject represents a subject in the RBAC API.
type RBACSubject struct {
	ID       string            `json:"id,omitempty"`
	Name     string            `json:"name"`
	Kind     string            `json:"kind,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// RBACPermission represents a single permission for a role.
type RBACPermission struct {
	Action          string `json:"action"`
	ObjectAttribute string `json:"objectAttribute"`
}

// RBACRole is backed by a subject-attribute (role) in the controlplane.
type RBACRole struct {
	ID          string           `json:"id,omitempty"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Permissions []RBACPermission `json:"permissions,omitempty"`
}

// RBACBinding assigns a role to many subjects.
type RBACBinding struct {
	RoleID     string   `json:"roleId"`
	SubjectIDs []string `json:"subjectIds"`
}

// RBACBindingByName assigns a role (by name) to many subjects (by name).
// Used by the upsert bindings API for seeding/import.
type RBACBindingByName struct {
	RoleName     string   `json:"roleName"`
	SubjectNames []string `json:"subjectNames"`
}

// RBACObject represents an object with attributes.
// Attributes are represented as key -> value pairs (e.g. "kind" -> "Pod").
type RBACObject struct {
	ID         string            `json:"id,omitempty"`
	Name       string            `json:"name"`
	Kind       string            `json:"kind,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// RBACUpsertObjectsRequest is used to upsert multiple objects.
type RBACUpsertObjectsRequest struct {
	Objects []RBACObject `json:"objects"`
}

// RBACUpsertSubjectsRequest is used to upsert multiple subjects.
type RBACUpsertSubjectsRequest struct {
	Subjects []RBACSubject `json:"subjects"`
}

// RBACUpsertRolesRequest is used to upsert multiple roles.
type RBACUpsertRolesRequest struct {
	Roles []RBACRole `json:"roles"`
}

// RBACUpsertBindingsRequest is used to upsert multiple bindings by logical names.
type RBACUpsertBindingsRequest struct {
	Bindings []RBACBindingByName `json:"bindings"`
}

// RBACSearchResponse is a generic paginated response wrapper for RBAC list APIs.
type RBACSearchResponse[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"nextCursor,omitempty"`
	Total      *int    `json:"total,omitempty"`
}

// RBACCreateSubject calls POST /api/v1/rbac/subjects.
func (c *HTTPControlPlaneClient) RBACCreateSubject(ctx context.Context, subj RBACSubject) (RBACSubject, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/subjects", subj)
	if err != nil {
		return RBACSubject{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return RBACSubject{}, c.parseErrorResponse(resp)
	}

	var result RBACSubject
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RBACSubject{}, fmt.Errorf("failed to decode RBAC subject response: %w", err)
	}

	return result, nil
}

// RBACGetSubject calls GET /api/v1/rbac/subjects/{id}.
func (c *HTTPControlPlaneClient) RBACGetSubject(ctx context.Context, id string) (RBACSubject, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/api/v1/rbac/subjects/%s", id), nil)
	if err != nil {
		return RBACSubject{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RBACSubject{}, c.parseErrorResponse(resp)
	}

	var result RBACSubject
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RBACSubject{}, fmt.Errorf("failed to decode RBAC subject response: %w", err)
	}

	return result, nil
}

// RBACCreateRole calls POST /api/v1/rbac/roles.
func (c *HTTPControlPlaneClient) RBACCreateRole(ctx context.Context, role RBACRole) (RBACRole, error) {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/roles", role)
	if err != nil {
		return RBACRole{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return RBACRole{}, c.parseErrorResponse(resp)
	}

	var result RBACRole
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RBACRole{}, fmt.Errorf("failed to decode RBAC role response: %w", err)
	}

	return result, nil
}

// RBACListRoles calls GET /api/v1/rbac/roles with optional query, limit, cursor.
func (c *HTTPControlPlaneClient) RBACListRoles(ctx context.Context, query string, limit int, cursor string) (RBACSearchResponse[RBACRole], error) {
	values := url.Values{}
	if query != "" {
		values.Set("query", query)
	}
	if limit > 0 {
		values.Set("limit", fmt.Sprintf("%d", limit))
	}
	if cursor != "" {
		values.Set("cursor", cursor)
	}

	path := "/api/v1/rbac/roles"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return RBACSearchResponse[RBACRole]{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RBACSearchResponse[RBACRole]{}, c.parseErrorResponse(resp)
	}

	var result RBACSearchResponse[RBACRole]
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RBACSearchResponse[RBACRole]{}, fmt.Errorf("failed to decode RBAC roles response: %w", err)
	}

	return result, nil
}

// RBACCreateBinding calls POST /api/v1/rbac/bindings.
func (c *HTTPControlPlaneClient) RBACCreateBinding(ctx context.Context, binding RBACBinding) error {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/bindings", binding)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// RBACUpsertObjects calls POST /api/v1/rbac/objects:upsert.
func (c *HTTPControlPlaneClient) RBACUpsertObjects(ctx context.Context, req RBACUpsertObjectsRequest) error {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/objects:upsert", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// RBACUpsertSubjects calls POST /api/v1/rbac/subjects:upsert.
func (c *HTTPControlPlaneClient) RBACUpsertSubjects(ctx context.Context, req RBACUpsertSubjectsRequest) error {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/subjects:upsert", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// RBACUpsertRoles calls POST /api/v1/rbac/roles:upsert.
func (c *HTTPControlPlaneClient) RBACUpsertRoles(ctx context.Context, req RBACUpsertRolesRequest) error {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/roles:upsert", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// RBACUpsertBindings calls POST /api/v1/rbac/bindings:upsert.
func (c *HTTPControlPlaneClient) RBACUpsertBindings(ctx context.Context, req RBACUpsertBindingsRequest) error {
	resp, err := c.makeRequest(ctx, "POST", "/api/v1/rbac/bindings:upsert", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return c.parseErrorResponse(resp)
	}

	return nil
}

// RBACListObjects calls GET /api/v1/rbac/objects with optional query, limit, cursor.
func (c *HTTPControlPlaneClient) RBACListObjects(ctx context.Context, query string, limit int, cursor string) (RBACSearchResponse[RBACObject], error) {
	values := url.Values{}
	if query != "" {
		values.Set("query", query)
	}
	if limit > 0 {
		values.Set("limit", fmt.Sprintf("%d", limit))
	}
	if cursor != "" {
		values.Set("cursor", cursor)
	}

	path := "/api/v1/rbac/objects"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}

	resp, err := c.makeRequest(ctx, "GET", path, nil)
	if err != nil {
		return RBACSearchResponse[RBACObject]{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RBACSearchResponse[RBACObject]{}, c.parseErrorResponse(resp)
	}

	var result RBACSearchResponse[RBACObject]
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxResponseBytes)).Decode(&result); err != nil {
		return RBACSearchResponse[RBACObject]{}, fmt.Errorf("failed to decode RBAC objects response: %w", err)
	}

	return result, nil
}
