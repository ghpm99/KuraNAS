package claudecli

const disabledHooksSettings = `{"disableAllHooks":true}`

func buildArguments(config Config, input RunInput, mcpConfigPath string) []string {
	arguments := []string{"-p", "--output-format", "stream-json", "--verbose"}
	if input.OnText != nil {
		arguments = append(arguments, "--include-partial-messages")
	}
	arguments = append(arguments,
		"--tools", "",
		"--strict-mcp-config",
		"--disable-slash-commands",
		"--settings", disabledHooksSettings,
	)
	return append(arguments, optionalArguments(config, input, mcpConfigPath)...)
}

func optionalArguments(config Config, input RunInput, mcpConfigPath string) []string {
	var arguments []string
	if config.Model != "" {
		arguments = append(arguments, "--model", config.Model)
	}
	if input.SystemPrompt != "" {
		arguments = append(arguments, "--system-prompt", input.SystemPrompt)
	}
	if mcpConfigPath != "" {
		arguments = append(arguments, "--mcp-config", mcpConfigPath)
	}
	if input.AllowedMCPServer != "" {
		arguments = append(arguments, "--allowedTools", "mcp__"+input.AllowedMCPServer)
	}
	if input.ResumeSessionID != "" {
		arguments = append(arguments, "--resume", input.ResumeSessionID)
	}
	if !input.PersistSession {
		arguments = append(arguments, "--no-session-persistence")
	}
	return arguments
}
