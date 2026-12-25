package demo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var serverFileContent = `package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Listening on port 8080")
	http.HandleFunc("/", handleIndex)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`

var serverFileContentWithLogging = `package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Listening on port 8080")
	http.HandleFunc("/", logged(handleIndex))
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func logged(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.Path)
		handler(w, r)
	}
}
`

var CommitAndPush = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Make a commit and push",
	ExtraCmdArgs: []string{},
	Skip:         false,
	IsDemo:       true,
	SetupConfig: func(config *config.AppConfig) {
		setDefaultDemoConfig(config)
		config.GetUserConfig().Gui.ShowFileTree = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("api/server.go", serverFileContent)
		shell.CreateFileAndAdd("docs/README.md", "# Server\n\nStart the server with go run ./api\n")
		shell.Commit("Add a server")

		shell.CreateNCommitsWithRandomMessages(30)
		shell.NewBranch("feature/demo")

		shell.CloneIntoRemote("origin")

		shell.SetBranchUpstream("feature/demo", "origin/feature/demo")

		shell.UpdateFile("api/server.go", serverFileContentWithLogging)
		shell.UpdateFile("docs/README.md", "# Server\n\nStart the server with go run ./api, it listens on port 8080\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SetCaptionPrefix("Stage a file")
		t.Wait(1000)

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("Unstaged changes"),
				Contains("api/server.go").IsSelected(),
				Contains("docs/README.md"),
				Contains("Staged changes"),
			).
			PressPrimaryAction().
			Lines(
				Contains("Unstaged changes"),
				Contains("docs/README.md").IsSelected(),
				Contains("Staged changes"),
				Contains("api/server.go"),
			).
			Wait(1000).
			SetCaptionPrefix("Commit our changes").
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Type("Log all requests").
			SwitchToDescription().
			Type("So that we can see who calls us").
			SwitchToSummary().
			Confirm()

		t.Views().Commits().
			TopLines(
				Contains("Log all requests"),
			)

		t.SetCaptionPrefix("Push to the remote")

		t.Views().Files().
			IsFocused().
			Press(keys.Universal.Push)
	},
})
