package install

// WorkspaceError uses the same empty action list and preview mode as a
// target resolution failure, before choosing any installation paths.
func WorkspaceError(root, command, resource, operation, agent string, preview bool, err error) Result {
	result := Service{}.errorResult(command, resource, operation, ScopeRepo, normalizeAgent(agent), preview,
		"Unable to resolve the workspace.", []CommandError{{Path: "workspace", Message: err.Error()}})
	if root != "" {
		result.Summary = "Run this command from the workspace root."
		result.NextAction = []NextAction{{Description: err.Error()}}
		if command == "repo init" || command == "repo config init" {
			result.NextAction = append(result.NextAction, NextAction{Description: "If you want a separate workspace in this directory, rerun with --here."})
		}
	}
	return result
}
