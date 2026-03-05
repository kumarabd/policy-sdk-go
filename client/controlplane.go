package client

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ControlPlaneClient defines the interface for policy management operations.
// This client is used by seeders, management tools, and other control plane operations.
type ControlPlaneClient interface {
	// Subjects
	CreateSubject(ctx context.Context, req CreateSubjectRequest) (SubjectResponse, error)
	GetSubject(ctx context.Context, id string) (SubjectResponse, error)
	ListSubjects(ctx context.Context, query string) (ListSubjectsResponse, error)
	UpdateSubject(ctx context.Context, id string, req UpdateSubjectRequest) (SubjectResponse, error)
	DeleteSubject(ctx context.Context, id string) error

	// Objects
	CreateObject(ctx context.Context, req CreateObjectRequest) (ObjectResponse, error)
	GetObject(ctx context.Context, id string) (ObjectResponse, error)
	ListObjects(ctx context.Context, query string) (ListObjectsResponse, error)
	UpdateObject(ctx context.Context, id string, req UpdateObjectRequest) (ObjectResponse, error)
	DeleteObject(ctx context.Context, id string) error

	// Subject Attributes
	CreateSubjectAttribute(ctx context.Context, req CreateSubjectAttributeRequest) (SubjectAttributeResponse, error)
	GetSubjectAttribute(ctx context.Context, id string) (SubjectAttributeResponse, error)
	ListSubjectAttributes(ctx context.Context, query string) (ListSubjectAttributesResponse, error)
	UpdateSubjectAttribute(ctx context.Context, id string, req UpdateSubjectAttributeRequest) (SubjectAttributeResponse, error)
	DeleteSubjectAttribute(ctx context.Context, id string) error

	// Object Attributes
	CreateObjectAttribute(ctx context.Context, req CreateObjectAttributeRequest) (ObjectAttributeResponse, error)
	GetObjectAttribute(ctx context.Context, id string) (ObjectAttributeResponse, error)
	ListObjectAttributes(ctx context.Context, query string) (ListObjectAttributesResponse, error)
	UpdateObjectAttribute(ctx context.Context, id string, req UpdateObjectAttributeRequest) (ObjectAttributeResponse, error)
	DeleteObjectAttribute(ctx context.Context, id string) error

	// Rules
	CreateRule(ctx context.Context, req CreateRuleRequest) (RuleResponse, error)
	GetRule(ctx context.Context, id string) (RuleResponse, error)
	ListRules(ctx context.Context, filters RuleFilters) (ListRulesResponse, error)
	UpdateRule(ctx context.Context, id string, req UpdateRuleRequest) (RuleResponse, error)
	DeleteRule(ctx context.Context, id string) error

	// Relationships
	CreateRelationship(ctx context.Context, req CreateRelationshipRequest) (RelationshipResponse, error)
	DeleteRelationship(ctx context.Context, req DeleteRelationshipRequest) error
	ListRelationships(ctx context.Context, filters RelationshipFilters) (ListRelationshipsResponse, error)

	// Revisions
	GetCurrentRevision(ctx context.Context) (RevisionResponse, error)
}

// --- Request/Response Types ---
// These types match the policy-machine API contract

// Subject types
type Subject struct {
	ID          uuid.UUID         `json:"id"`
	ExternalID  string            `json:"external_id,omitempty"`
	Email       string            `json:"email,omitempty"`
	Display     string            `json:"display,omitempty"`
	DisplayName string            `json:"displayName"`
	Kind        string            `json:"kind,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	CreatedAt   time.Time         `json:"createdAt,omitempty"`
}

type CreateSubjectRequest struct {
	ExternalID string `json:"external_id"`
	Email      string `json:"email,omitempty"`
	Display    string `json:"display,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

type UpdateSubjectRequest struct {
	Email   string `json:"email,omitempty"`
	Display string `json:"display,omitempty"`
}

type SubjectResponse struct {
	Subject  Subject `json:"subject"`
	Revision int64   `json:"revision"`
}

type ListSubjectsResponse struct {
	Subjects []Subject `json:"subjects"`
	Cursor   string    `json:"cursor,omitempty"`
	HasMore  bool      `json:"has_more"`
}

// Object types
type Object struct {
	ID          uuid.UUID         `json:"id"`
	ExternalID  string            `json:"external_id,omitempty"`
	Display     string            `json:"display,omitempty"`
	DisplayName string            `json:"displayName"`
	Kind        string            `json:"kind,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	CreatedAt   time.Time         `json:"createdAt,omitempty"`
}

type CreateObjectRequest struct {
	ExternalID string `json:"external_id"`
	Display    string `json:"display,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

type UpdateObjectRequest struct {
	Display string `json:"display,omitempty"`
}

type ObjectResponse struct {
	Object   Object `json:"object"`
	Revision int64  `json:"revision"`
}

type ListObjectsResponse struct {
	Objects []Object `json:"objects"`
	Cursor  string   `json:"cursor,omitempty"`
	HasMore bool     `json:"has_more"`
}

// Subject Attribute types
type SubjectAttribute struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	AttributeType string    `json:"attribute_type"` // "native" or "custom"
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateSubjectAttributeRequest struct {
	Name          string     `json:"name"`
	AttributeType string     `json:"attribute_type,omitempty"` // "native" or "custom" (defaults to "native")
	ParentName    string     `json:"parent_name,omitempty"`
	ParentID      *uuid.UUID `json:"parent_id,omitempty"`
}

type UpdateSubjectAttributeRequest struct {
	Name string `json:"name"`
}

type SubjectAttributeResponse struct {
	Attribute SubjectAttribute `json:"attribute"`
	Revision  int64            `json:"revision"`
}

type ListSubjectAttributesResponse struct {
	Attributes []SubjectAttribute `json:"attributes"`
	Cursor     string             `json:"cursor,omitempty"`
	HasMore    bool               `json:"has_more"`
}

// Object Attribute types
type ObjectAttribute struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	AttributeType string    `json:"attribute_type"` // "native" or "custom"
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateObjectAttributeRequest struct {
	Name          string     `json:"name"`
	AttributeType string     `json:"attribute_type,omitempty"` // "native" or "custom" (defaults to "native")
	ParentName    string     `json:"parent_name,omitempty"`
	ParentID      *uuid.UUID `json:"parent_id,omitempty"`
}

type UpdateObjectAttributeRequest struct {
	Name string `json:"name"`
}

type ObjectAttributeResponse struct {
	Attribute ObjectAttribute `json:"attribute"`
	Revision  int64           `json:"revision"`
}

type ListObjectAttributesResponse struct {
	Attributes []ObjectAttribute `json:"attributes"`
	Cursor     string            `json:"cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// Rule types
type NodeRef struct {
	Type string    `json:"type"` // "subject", "subject-attribute", "object", "object-attribute"
	ID   uuid.UUID `json:"id"`
}

type CreateRuleRequest struct {
	SubjectSelector NodeRef  `json:"subject_selector"`
	ObjectSelector  NodeRef  `json:"object_selector"`
	Actions         []string `json:"actions"`
}

type UpdateRuleRequest struct {
	Actions []string `json:"actions"`
}

type Rule struct {
	ID              uuid.UUID `json:"id"`
	SubjectSelector NodeRef   `json:"subject_selector"`
	ObjectSelector  NodeRef   `json:"object_selector"`
	Actions         []string  `json:"actions"`
	CreatedAt       time.Time `json:"created_at"`
}

type RuleResponse struct {
	Rule     Rule  `json:"rule"`
	Revision int64 `json:"revision"`
}

type RuleFilters struct {
	SubjectScopeID string `json:"subject_scope_id,omitempty"`
	ObjectScopeID  string `json:"object_scope_id,omitempty"`
}

type ListRulesResponse struct {
	Rules   []Rule `json:"rules"`
	Cursor  string `json:"cursor,omitempty"`
	HasMore bool   `json:"has_more"`
}

// Relationship types
type CreateRelationshipRequest struct {
	From NodeRef `json:"from"`
	To   NodeRef `json:"to"`
	Kind string  `json:"kind"` // "assignment" or "member"
}

type DeleteRelationshipRequest struct {
	From NodeRef `json:"from"`
	To   NodeRef `json:"to"`
	Kind string  `json:"kind"`
}

type Relationship struct {
	From      NodeRef   `json:"from"`
	To        NodeRef   `json:"to"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"created_at"`
}

type RelationshipResponse struct {
	Relationship Relationship `json:"relationship"`
	Revision     int64        `json:"revision"`
}

type RelationshipFilters struct {
	FromType string `json:"from_type,omitempty"`
	FromID   string `json:"from_id,omitempty"`
	ToType   string `json:"to_type,omitempty"`
	ToID     string `json:"to_id,omitempty"`
	Kind     string `json:"kind,omitempty"`
}

type ListRelationshipsResponse struct {
	Relationships []Relationship `json:"relationships"`
	Cursor        string         `json:"cursor,omitempty"`
	HasMore       bool           `json:"has_more"`
}

// Revision types
type RevisionResponse struct {
	TenantID string `json:"tenant_id"`
	Revision int64  `json:"revision"`
}
