// Package command provides the command palette and action registry.
package command

import "strings"

// Action represents a registered command.
type Action struct {
	ID       string
	Label    string
	Shortcut string
}

// Registry stores all available actions.
type Registry struct {
	actions []Action
}

// NewRegistry creates an empty action registry.
func NewRegistry() *Registry {
	return &Registry{
		actions: make([]Action, 0, 64),
	}
}

// Register adds an action to the registry.
func (r *Registry) Register(a Action) {
	r.actions = append(r.actions, a)
}

// All returns all registered actions.
func (r *Registry) All() []Action {
	return r.actions
}

// Filter returns actions whose Label or ID contain the query (case-insensitive).
func (r *Registry) Filter(query string) []Action {
	if query == "" {
		return r.actions
	}

	var result []Action
	query = strings.ToLower(query)
	for _, a := range r.actions {
		if strings.Contains(strings.ToLower(a.Label), query) ||
			strings.Contains(strings.ToLower(a.ID), query) {
			result = append(result, a)
		}
	}
	return result
}
