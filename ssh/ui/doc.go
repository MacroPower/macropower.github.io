// Package ui is the terminal app that a visitor sees over SSH. It works like
// k9s, a terminal UI for Kubernetes clusters. The posts, projects, CV entries,
// links, and sponsors of the site are its resources.
//
// [App.Run] prints the same resources for a visitor who gives ssh a command.
//
// [App.Model] creates the model of one session. The model keeps a stack of
// screens, and the breadcrumbs show that stack. Each screen is a dashboard, a
// table, a text to read, a simulated shell, or a dialog on top of another
// screen. It draws the body between the header and the breadcrumbs. The header
// of a large window shows the [visitor.Facts] of the session. Sessions share
// one [content.Site] and never write to it. They also share the posts that they
// render and the pictures in them.
//
// Each session also has a simulated Kubernetes cluster of its own, whose pods
// the visitor can delete. The pod of etcd has a simulated shell, whose files
// exist only in memory.
package ui
