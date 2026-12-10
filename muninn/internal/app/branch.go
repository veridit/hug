package app

import (
	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/muninn/internal/project"
)

// WorkBranch is the branch to record on a memory written from cwd (x1t1t1):
// the checked-out branch when cwd is in a linked worktree, or on a branch
// other than the main worktree's. Work on the main checkout's own branch, a
// detached HEAD or outside git records nothing.
func WorkBranch(cwd string) string {
	if cwd == "" {
		return ""
	}
	here, err := where(cwd)
	if err != nil || here.Branch == "" {
		return ""
	}
	if here.Linked {
		return here.Branch
	}
	// The main checkout switched to a feature branch is branch work too.
	if d := defaultBranch(here.Main); d != "" && here.Branch != d {
		return here.Branch
	}
	return ""
}

// where is gitbranch.Where, read from the checkout's files when they can be
// read plainly, and asked of git otherwise (jpt1cq: a remember looked its
// branch up with five git processes while its heap was large, and a child
// started then keeps that heap in hug mcp's footprint). Read fresh on every
// call: a branch is never cached.
func where(dir string) (gitbranch.Place, error) {
	if p, ok := project.ReadPlace(dir); ok {
		return gitbranch.Place{Branch: p.Branch, Worktree: p.Worktree, Main: p.Main, Linked: p.Linked}, nil
	}
	return gitbranch.Where(dir)
}

// defaultBranch is gitbranch.DefaultBranch, read from files when it can be.
func defaultBranch(main string) string {
	if b, ok := project.ReadDefaultBranch(main); ok {
		return b
	}
	return gitbranch.DefaultBranch(main)
}

// workBranch is WorkBranch for the folder this binding was opened for.
func (b Binding) workBranch() string {
	if b.context == nil {
		return ""
	}
	return WorkBranch(b.context.cwd)
}

// workRepo is the main checkout of the repository the binding's folder is
// in, "" outside git: where a memory's task or branch condition is checked
// (ez50rb).
func (b Binding) workRepo() string {
	if b.context == nil || b.context.cwd == "" {
		return ""
	}
	here, err := where(b.context.cwd)
	if err != nil {
		return ""
	}
	return here.Main
}
