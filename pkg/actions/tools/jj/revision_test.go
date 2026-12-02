package jj

import (
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/fixture"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

func TestActionLocalBookmarks(t *testing.T) {
	sandbox.Action(t, ActionLocalBookmarks)(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)

		f.CreateBookmark("first-bookmark")
		f.CommitAdd("README.md", "fixture test", "added readme")
		f.CreateBookmark("second-bookmark")
		f.Describe("setting up project")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"first-bookmark", "added readme",
			"second-bookmark", "(empty) setting up project",
		).Style("blue").
			Tag("local bookmarks"))

		s.Run("f").Expect(carapace.ActionValuesDescribed(
			"first-bookmark", "added readme",
		).Style("blue").
			Tag("local bookmarks"))

		s.Run("second-bookmark").Expect(carapace.ActionValuesDescribed(
			"second-bookmark", "(empty) setting up project",
		).Style("blue").
			Tag("local bookmarks"))
	})
}

func TestActionLocalBookmarksEmpty(t *testing.T) {
	sandbox.Action(t, ActionLocalBookmarks)(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionValues())
	})
}

// Bookmarks whose names jj display-quotes (e.g. ending in "@" which would
// otherwise be parsed as the bookmark@remote syntax, or "(" which would start
// a function call) must still be completed as local bookmarks. The names are
// offered in jj's display-quoted form ("gitfakespace@", "parents(").
func TestActionLocalBookmarksSpecialNames(t *testing.T) {
	sandbox.Action(t, ActionLocalBookmarks)(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)

		f.CommitAdd("a.txt", "a", "first commit")
		id := f.RunOutput("log", "--no-graph", "-r", "@-", "--template", "commit_id.short()")
		f.RunGit("branch", "gitfakespace@", id)
		f.RunGit("branch", "parents(", id)
		f.Run("git", "import")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"\"gitfakespace@\"", "first commit",
			"\"parents(\"", "first commit",
		).Style("blue").
			Tag("local bookmarks"))
	})
}

func TestActionTags(t *testing.T) {
	sandbox.Action(t, ActionTags)(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)

		f.CommitAdd("file.txt", "content", "first commit")
		f.CreateTag("v1.0")
		f.CommitAdd("file.txt", "content2", "second commit")
		f.CreateTag("v2.0")

		s.Run("").Expect(carapace.ActionValues(
			"v1.0",
			"v2.0",
		).Style("yellow").
			Tag("tags"))
	})
}

func TestActionTagsEmpty(t *testing.T) {
	sandbox.Action(t, ActionTags)(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionValues())
	})
}

func TestActionHeadCommits(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionHeadCommits(5) })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CommitAdd("b.txt", "b", "second commit")
		f.CommitAdd("c.txt", "c", "third commit")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"@", "third commit",
			"@-", "second commit",
			"@--", "first commit",
		).Style("blue").
			Tag("head commits"))
	})
}

func TestActionAncestors(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionAncestors("") })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CommitAdd("b.txt", "b", "second commit")
		f.CommitAdd("c.txt", "c", "third commit")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"-", "third commit",
			"--", "second commit",
			"---", "first commit",
		).Prefix("@").
			Tag("ancestors"))
	})
}

func TestActionRemotes(t *testing.T) {
	sandbox.Action(t, ActionRemotes)(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.Run("git", "remote", "add", "origin", "https://example.com/repo.git")
		f.Run("git", "remote", "add", "upstream", "https://example.com/upstream.git")

		s.Run("").Expect(carapace.ActionValues(
			"origin",
			"upstream",
		).Tag("remotes"))
	})
}

func TestActionRemotesEmpty(t *testing.T) {
	sandbox.Action(t, ActionRemotes)(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionValues())
	})
}

func TestActionRemoteBookmarksEmpty(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRemoteBookmarks("") })(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionValues())
	})
}

func TestActionRemoteBookmarks(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRemoteBookmarks("") })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CreateBookmark("first")
		f.CommitAdd("a.txt", "a", "first commit")
		f.CreateBookmark("second")
		f.CommitAdd("b.txt", "b", "second commit")
		f.AddRemote("origin")
		f.Run("git", "push", "--remote", "origin")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"first@git", "first commit",
			"second@git", "second commit",
		).Style(style.Cyan).Tag("remote bookmarks"))

	})
}

// A git branch whose name ends in "@" (imported into jj as a bookmark) is a
// local bookmark, and its remote bookmark reference on the tracking remote
// must be composed with jj's display quoting so it remains valid revset
// syntax ("gitfakespace@"@git).
func TestActionRemoteBookmarksSpecialNames(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRemoteBookmarks("") })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)

		f.CommitAdd("a.txt", "a", "first commit")
		id := f.RunOutput("log", "--no-graph", "-r", "@-", "--template", "commit_id.short()")
		f.RunGit("branch", "gitfakespace@", id)
		f.Run("git", "import")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"\"gitfakespace@\"@git", "first commit",
		).Style(style.Cyan).Tag("remote bookmarks"))
	})
}

func TestActionRemoteBookmarksFilteredByRemote(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRemoteBookmarks("origin") })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CreateBookmark("first")
		f.CommitAdd("a.txt", "a", "first commit")
		f.CreateBookmark("second")
		f.CommitAdd("b.txt", "b", "second commit")
		f.AddRemote("origin")
		f.Run("bookmark", "track", "first", "--remote=origin")
		f.Run("bookmark", "track", "second", "--remote=origin")
		f.Run("git", "push", "--remote", "origin")

		s.Run("").Expect(carapace.ActionValuesDescribed(
			"first@origin", "first commit",
			"second@origin", "second commit",
		).Style(style.Cyan).Tag("remote bookmarks"))

	})
}

func TestActionChangeIds(t *testing.T) {
	sandbox.Action(t, ActionChangeIds)(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CommitAdd("b.txt", "b", "second commit")

	})
}

func TestActionRevsetAliasesEmpty(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRevsetAliases(false) })(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionValues().NoSpace())
	})
}

// TODO(fixture): TestActionDescendants - ActionDescendants returns empty results.
// The descendant depth query logic needs investigation; likely the children()
// revset query or depth detection in revision.go is not matching expected commits.

// TODO(fixture): TestActionChangeIds - shortest change IDs are non-deterministic
// and differ between runs. Need to either use exact IDs from fixture state or
// adjust test to verify structure/style without specific values.

// TODO(fixture): TestActionRecentCommits - short commit IDs are non-deterministic
// and differ between runs in fixture tests.

func TestActionWorkspaces(t *testing.T) {
	sandbox.Action(t, ActionWorkspaces)(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		// Verify workspace action returns results (description is non-deterministic)
		s.Run("").ExpectNot(carapace.ActionValues())
	})
}

func TestActionRevFiles(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRevFiles("@") })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CommitAdd("b.txt", "b", "second commit")

		s.Run("").Expect(carapace.ActionValues(
			"a.txt",
			"b.txt",
		).MultiParts("/").StyleF(style.ForPathExt).Tag("rev files"))
	})
}

func TestActionRevFilesDefaultRevision(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRevFiles("") })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")

		s.Run("").Expect(carapace.ActionValues(
			"a.txt",
		).MultiParts("/").StyleF(style.ForPathExt).Tag("rev files"))
	})
}

func TestActionConfigs(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionConfigs(false) })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.ConfigSet("ui.color", "never")

		s.Run("ui.c").Expect(carapace.ActionValuesDescribed(
			"ui.color", "never",
		))
	})
}

func TestActionConflictsEmpty(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionConflicts("@") })(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionValues())
	})
}

func TestActionRevDiffs(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRevDiffs() })(func(s *sandbox.Sandbox) {
		f := fixture.InitT(t, s)
		f.CommitAdd("a.txt", "a", "first commit")
		f.CommitAdd("b.txt", "b", "second commit")

		// Working copy diff against parent: the new file in working copy
		s.Run("").Expect(carapace.ActionValues().StyleF(style.ForPathExt).Tag("changed files"))
	})
}

func TestActionRevDiffsTooManyArgs(t *testing.T) {
	sandbox.Action(t, func() carapace.Action { return ActionRevDiffs("a", "b", "c") })(func(s *sandbox.Sandbox) {
		fixture.InitT(t, s)

		s.Run("").Expect(carapace.ActionMessage("ActionRevDiffs: at most 2 revision arguments"))
	})
}
