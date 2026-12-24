package git_commands

import (
	"fmt"
	"strings"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/samber/lo"
)

var ErrInvalidCommitIndex = errors.New("invalid commit index")

type CommitCommands struct {
	*GitCommon
}

func NewCommitCommands(gitCommon *GitCommon) *CommitCommands {
	return &CommitCommands{
		GitCommon: gitCommon,
	}
}

// ResetAuthor resets the author of the topmost commit, which is the given one
func (self *CommitCommands) ResetAuthor(headCommit *models.Commit) error {
	skipHooks, err := self.shouldSkipHooksWhenAmending(headCommit)
	if err != nil {
		return err
	}

	cmdArgs := NewGitCmd("commit").
		ArgIf(skipHooks, "--no-verify").
		Arg("--allow-empty", "--allow-empty-message", "--only", "--no-edit", "--amend", "--reset-author").
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// Sets the author of the topmost commit, which is the given one, to the supplied value. Value is expected to be of the form 'Name <Email>'
func (self *CommitCommands) SetAuthor(headCommit *models.Commit, value string) error {
	skipHooks, err := self.shouldSkipHooksWhenAmending(headCommit)
	if err != nil {
		return err
	}

	cmdArgs := NewGitCmd("commit").
		ArgIf(skipHooks, "--no-verify").
		Arg("--allow-empty", "--allow-empty-message", "--only", "--no-edit", "--amend", "--author="+value).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// Add a commit's coauthor using Github/Gitlab Co-authored-by metadata. Value is expected to be of the form 'Name <Email>'
func (self *CommitCommands) AddCoAuthor(hash string, author string) error {
	message, err := self.GetCommitMessage(hash)
	if err != nil {
		return err
	}

	message = AddCoAuthorToMessage(message, author)

	cmdArgs := NewGitCmd("commit").
		ArgIf(self.shouldSkipHooksForMessage(message), "--no-verify").
		Arg("--allow-empty", "--amend", "--only", "-m", message).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

func AddCoAuthorToMessage(message string, author string) string {
	subject, body, _ := strings.Cut(message, "\n")

	return strings.TrimSpace(subject) + "\n\n" + AddCoAuthorToDescription(strings.TrimSpace(body), author)
}

func AddCoAuthorToDescription(description string, author string) string {
	description = strings.TrimRight(description, "\n")
	if description != "" {
		lines := strings.Split(description, "\n")
		if strings.HasPrefix(lines[len(lines)-1], "Co-authored-by:") {
			description += "\n"
		} else {
			description += "\n\n"
		}
	}

	return description + fmt.Sprintf("Co-authored-by: %s", author)
}

// ResetToCommit reset to commit
func (self *CommitCommands) ResetToCommit(hash string, strength string, envVars []string) error {
	cmdArgs := NewGitCmd("reset").Arg("--"+strength, hash).ToArgv()

	return self.cmd.New(cmdArgs).
		// prevents git from prompting us for input which would freeze the program
		// TODO: see if this is actually needed here
		AddEnvVars("GIT_TERMINAL_PROMPT=0").
		AddEnvVars(envVars...).
		Run()
}

// ShouldSkipHooks returns whether a commit with the given message is made with
// --no-verify. This is the case if its summary starts with one of the
// configured prefixes. For a fixup!, squash! or amend! commit, it is also the
// case if the commit that it belongs to has a subject with one of the prefixes
// after an autosquash rebase. So with the prefix "WIP", a fixup! commit for a
// WIP commit skips the hooks too.
func (self *CommitCommands) ShouldSkipHooks(summary string, description string) bool {
	targetSubject := subjectAfterAutosquash(summary, description)
	return lo.SomeBy(self.UserConfig().Git.SkipHookPrefixes, func(prefix string) bool {
		return strings.HasPrefix(summary, prefix) || strings.HasPrefix(targetSubject, prefix)
	})
}

func (self *CommitCommands) shouldSkipHooksForMessage(message string) bool {
	summary, description, _ := strings.Cut(message, "\n")
	return self.ShouldSkipHooks(summary, description)
}

// shouldSkipHooksWhenAmending returns whether amending the given commit without
// changing its message is done with --no-verify.
func (self *CommitCommands) shouldSkipHooksWhenAmending(commit *models.Commit) (bool, error) {
	// The description matters only for amend! commits, so ask git for it only
	// then
	if !strings.HasPrefix(commit.Name, "amend! ") {
		return self.ShouldSkipHooks(commit.Name, ""), nil
	}

	return self.ShouldSkipHooksWhenAmendingRef(commit.Hash())
}

// ShouldSkipHooksWhenAmendingRef is like shouldSkipHooksWhenAmending, but asks
// git for the message of the commit that ref points to.
func (self *CommitCommands) ShouldSkipHooksWhenAmendingRef(ref string) (bool, error) {
	message, err := self.GetCommitMessage(ref)
	if err != nil {
		return false, err
	}
	return self.shouldSkipHooksForMessage(message), nil
}

// subjectAfterAutosquash returns the subject that the commit that the given
// fixup!, squash! or amend! commit belongs to has after an autosquash rebase.
// For a fixup! or squash! commit, this is its subject without these prefixes;
// for an amend! commit, it is the first line of its description. For any other
// commit, it returns the summary unchanged.
func subjectAfterAutosquash(summary string, description string) string {
	if strings.HasPrefix(summary, "amend! ") {
		firstLine, _, _ := strings.Cut(strings.TrimLeft(description, "\n"), "\n")
		return firstLine
	}

	subject, _ := IsFixupCommit(summary)
	return subject
}

func (self *CommitCommands) CommitCmdObj(summary string, description string, forceSkipHooks bool) *oscommands.CmdObj {
	messageArgs := self.commitMessageArgs(summary, description)
	cmdArgs := NewGitCmd("commit").
		ArgIf(forceSkipHooks || self.ShouldSkipHooks(summary, description), "--no-verify").
		ArgIf(self.signoffFlag() != "", self.signoffFlag()).
		Arg(messageArgs...).
		ToArgv()

	return self.cmd.New(cmdArgs)
}

func (self *CommitCommands) RewordLastCommitInEditorCmdObj() *oscommands.CmdObj {
	return self.cmd.New(NewGitCmd("commit").Arg("--allow-empty", "--amend", "--only").ToArgv())
}

// RewordLastCommitInEditorWithMessageFileCmdObj opens the editor with the
// message in tmpMessageFile, which holds the given summary and description.
// These decide whether the hooks are skipped. The user may still change the
// message in the editor, and the decision doesn't take that into account.
func (self *CommitCommands) RewordLastCommitInEditorWithMessageFileCmdObj(tmpMessageFile string, summary string, description string) *oscommands.CmdObj {
	return self.cmd.New(NewGitCmd("commit").
		ArgIf(self.ShouldSkipHooks(summary, description), "--no-verify").
		Arg("--allow-empty", "--amend", "--only", "--edit", "--file="+tmpMessageFile).ToArgv())
}

// CommitInEditorWithMessageFileCmdObj is like
// RewordLastCommitInEditorWithMessageFileCmdObj, but for a new commit.
func (self *CommitCommands) CommitInEditorWithMessageFileCmdObj(tmpMessageFile string, summary string, description string, forceSkipHooks bool) *oscommands.CmdObj {
	return self.cmd.New(NewGitCmd("commit").
		ArgIf(forceSkipHooks || self.ShouldSkipHooks(summary, description), "--no-verify").
		Arg("--edit").
		Arg("--file="+tmpMessageFile).
		ArgIf(self.signoffFlag() != "", self.signoffFlag()).
		ToArgv())
}

// RewordLastCommit rewords the topmost commit with the given message
func (self *CommitCommands) RewordLastCommit(summary string, description string) *oscommands.CmdObj {
	messageArgs := self.commitMessageArgs(summary, description)

	cmdArgs := NewGitCmd("commit").
		ArgIf(self.ShouldSkipHooks(summary, description), "--no-verify").
		Arg("--allow-empty", "--amend", "--only").
		Arg(messageArgs...).
		ToArgv()

	return self.cmd.New(cmdArgs)
}

func (self *CommitCommands) commitMessageArgs(summary string, description string) []string {
	args := []string{"-m", summary}

	if description != "" {
		args = append(args, "-m", description)
	}

	if strings.TrimSpace(summary) == "" && strings.TrimSpace(description) == "" {
		args = append(args, "--allow-empty-message")
	}

	return args
}

// runs git commit without the -m argument meaning it will invoke the user's editor
func (self *CommitCommands) CommitEditorCmdObj() *oscommands.CmdObj {
	cmdArgs := NewGitCmd("commit").
		ArgIf(self.signoffFlag() != "", self.signoffFlag()).
		ToArgv()

	return self.cmd.New(cmdArgs)
}

func (self *CommitCommands) signoffFlag() string {
	if self.UserConfig().Git.Commit.SignOff {
		return "--signoff"
	}
	return ""
}

func (self *CommitCommands) GetCommitMessage(commitHash string) (string, error) {
	cmdArgs := NewGitCmd("log").
		Arg("--format=%B", "--max-count=1", commitHash).
		Config("log.showsignature=false").
		ToArgv()

	message, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	return strings.ReplaceAll(strings.TrimSpace(message), "\r\n", "\n"), err
}

func (self *CommitCommands) GetCommitSubject(commitHash string) (string, error) {
	cmdArgs := NewGitCmd("log").
		Arg("--format=%s", "--max-count=1", commitHash).
		Config("log.showsignature=false").
		ToArgv()

	subject, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	return strings.TrimSpace(subject), err
}

// GetCommitHeaderAndMessage returns the commit's header (hash, refs, author and
// date) and its message, in color, as they appear at the top of its diff.
func (self *CommitCommands) GetCommitHeaderAndMessage(commitHash string) (string, error) {
	cmdArgs := NewGitCmd("show").
		Arg("--no-patch", "--decorate", "--color=always", commitHash).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog().RunWithOutput()
}

func (self *CommitCommands) GetCommitDiff(commitHash string) (string, error) {
	cmdArgs := NewGitCmd("show").Arg("--no-color", commitHash).ToArgv()

	diff, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	return diff, err
}

type Author struct {
	Name  string
	Email string
}

func (self *CommitCommands) GetCommitAuthor(commitHash string) (Author, error) {
	cmdArgs := NewGitCmd("show").
		Arg("--no-patch", "--pretty=format:%an%x00%ae", commitHash).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return Author{}, err
	}

	split := strings.SplitN(strings.TrimSpace(output), "\x00", 2)
	if len(split) < 2 {
		return Author{}, errors.New("unexpected git output")
	}

	author := Author{Name: split[0], Email: split[1]}
	return author, err
}

func (self *CommitCommands) GetCommitMessageFirstLine(hash string) (string, error) {
	return self.GetCommitMessagesFirstLine([]string{hash})
}

func (self *CommitCommands) GetCommitMessagesFirstLine(hashes []string) (string, error) {
	cmdArgs := NewGitCmd("show").
		Arg("--no-patch", "--pretty=format:%s").
		Arg(hashes...).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog().RunWithOutput()
}

func (self *CommitCommands) GetCommitsOneline(hashes []string) (string, error) {
	cmdArgs := NewGitCmd("show").
		Arg("--no-patch", "--oneline").
		Arg(hashes...).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog().RunWithOutput()
}

// AmendHead amends HEAD, which is the given commit, with whatever is staged in
// your working tree
func (self *CommitCommands) AmendHead(headCommit *models.Commit) error {
	skipHooks, err := self.shouldSkipHooksWhenAmending(headCommit)
	if err != nil {
		return err
	}

	return self.AmendHeadCmdObj(skipHooks).Run()
}

func (self *CommitCommands) AmendHeadCmdObj(skipHooks bool) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("commit").
		ArgIf(skipHooks, "--no-verify").
		Arg("--amend", "--no-edit", "--allow-empty", "--allow-empty-message").
		ToArgv()

	return self.cmd.New(cmdArgs)
}

// ShowCmdObj shows a commit and its diff, or with reverse, its diff the other way
// round
func (self *CommitCommands) ShowCmdObj(hash string, reverse bool, filterPaths []string, mode DiffMode) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("show").
		ParseableDiffPrefixes().
		AddCommonDiffArgs(self.diffRendererConfigManager, self.diffOptionsManager, mode).
		Arg("--submodule").
		Arg("--color="+mode.colorArg(self.diffRendererConfigManager)).
		Arg("--stat").
		Arg("--decorate").
		Arg("-p").
		ArgIf(reverse, "-R").
		Arg(hash).
		Arg("--").
		Arg(filterPaths...).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog()
}

// ShowLinesCmdObj shows a commit like ShowCmdObj, but with only the changes
// of the given ranges of lines of the file at path, as git log -L shows them.
// The ranges are ranges of lines in the commit's version of the file, and
// path is the file's path in the commit.
func (self *CommitCommands) ShowLinesCmdObj(hash string, path string, ranges []models.LineRange, mode DiffMode) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("log").
		ParseableDiffPrefixes().
		AddCommonDiffArgs(self.diffRendererConfigManager, self.diffOptionsManager, mode).
		Arg("--color="+mode.colorArg(self.diffRendererConfigManager)).
		Arg("--decorate").
		Arg(lo.Map(ranges, func(lines models.LineRange, _ int) string {
			return fmt.Sprintf("-L%d,%d:%s", lines.Start, lines.End, path)
		})...).
		// The commit is the first one from itself on that changes the lines
		Arg("-1", hash).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog()
}

func (self *CommitCommands) ShowFileContentCmdObj(hash string, filePath string) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("show").
		Arg(fmt.Sprintf("%s:%s", hash, filePath)).
		ToArgv()
	return self.cmd.New(cmdArgs).DontLog()
}

// Revert reverts the selected commits by hash. If isMerge is true, we'll pass -m 1
// to say we want to revert the first parent of the merge commit, which is the one
// people want in 99.9% of cases. In current git versions we could unconditionally
// pass -m 1 even for non-merge commits, but older versions of git choke on it.
func (self *CommitCommands) Revert(hashes []string, isMerge bool) error {
	cmdArgs := NewGitCmd("revert").
		ArgIf(isMerge, "-m", "1").
		Arg(hashes...).
		ToArgv()

	return abortSequenceAfterLockError(self.cmd.New(cmdArgs), self.repoPaths.WorktreeGitDirPath(), len(hashes),
		func() *oscommands.CmdObj {
			return self.cmd.New(NewGitCmd("revert").Arg("--abort").ToArgv())
		}).Run()
}

// CreateFixupCommit creates a commit that fixes up a previous commit
func (self *CommitCommands) CreateFixupCommit(commit *models.Commit) error {
	// This is the subject that git gives the fixup commit
	subject := "fixup! " + commit.Name
	return self.createFixupCommit(commit.Hash(), self.ShouldSkipHooks(subject, ""))
}

func (self *CommitCommands) createFixupCommit(hash string, skipHooks bool) error {
	cmdArgs := NewGitCmd("commit").
		ArgIf(skipHooks, "--no-verify").
		Arg("--fixup=" + hash).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// Check whether the given subject line is the subject of a fixup commit, and
// returns (trimmedSubject, true) if so (where trimmedSubject is the subject
// with all fixup prefixes removed), or (subject, false) if not.
func IsFixupCommit(subject string) (string, bool) {
	prefixes := []string{"fixup! ", "squash! ", "amend! "}
	trimPrefix := func(s string) (string, bool) {
		for _, prefix := range prefixes {
			if trimmedSubject, ok := strings.CutPrefix(s, prefix); ok {
				return trimmedSubject, true
			}
		}
		return s, false
	}

	if subject, wasTrimmed := trimPrefix(subject); wasTrimmed {
		for {
			// handle repeated prefixes like "fixup! amend! fixup! Subject"
			if subject, wasTrimmed = trimPrefix(subject); !wasTrimmed {
				break
			}
		}
		return subject, true
	}

	return subject, false
}

// ShouldSkipHooksForAmendCommit returns whether CreateAmendCommit skips the
// hooks.
func (self *CommitCommands) ShouldSkipHooksForAmendCommit(originalSubject string, newSubject string) bool {
	// Only the first line of the amend! commit's description matters, and this
	// is the new subject
	return self.ShouldSkipHooks("amend! "+originalSubject, newSubject)
}

// CreateAmendCommit creates a commit that changes the commit message of a previous commit
func (self *CommitCommands) CreateAmendCommit(originalSubject, newSubject, newDescription string, includeFileChanges bool) error {
	description := newSubject
	if newDescription != "" {
		description += "\n\n" + newDescription
	}
	cmdArgs := NewGitCmd("commit").
		ArgIf(self.ShouldSkipHooksForAmendCommit(originalSubject, newSubject), "--no-verify").
		Arg("-m", "amend! "+originalSubject).
		Arg("-m", description).
		ArgIf(!includeFileChanges, "--only", "--allow-empty").
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// a value of 0 means the head commit, 1 is the parent commit, etc
func (self *CommitCommands) GetCommitMessageFromHistory(value int) (string, error) {
	cmdArgs := NewGitCmd("log").Arg("-1", fmt.Sprintf("--skip=%d", value), "--pretty=%H").
		ToArgv()

	hash, _ := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	formattedHash := strings.TrimSpace(hash)
	if len(formattedHash) == 0 {
		return "", ErrInvalidCommitIndex
	}
	return self.GetCommitMessage(formattedHash)
}
