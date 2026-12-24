package config

// NewDummyAppConfig creates a new dummy AppConfig for testing
func NewDummyAppConfig() *AppConfig {
	appConfig := &AppConfig{
		name:                   "lazygit",
		version:                "unversioned",
		debug:                  false,
		userConfig:             GetDefaultConfig(),
		githubPullRequestCache: newGithubPullRequestCache(""),
	}
	return appConfig
}
