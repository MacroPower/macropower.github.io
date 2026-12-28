// Package server runs a Bubble Tea app for anyone who connects over SSH.
//
// The server is meant for the public internet. It accepts every user without
// a credential and gives each session its own copy of the app. A
// session with a command gets the output of [CommandFunc] instead, and the
// server never starts a process for it. The server refuses subsystems such as
// SFTP, and the forwarding of ports, agents, and X11.
//
// Every way that a session ends, other than a lost connection, restores the
// visitor's terminal first. That includes the idle timeout, the session
// timeout, a panic in the app, and a shutdown of the server. A session that
// the server refuses gets one line that says why and a nonzero exit status.
//
// A visitor who quits gets one line in the normal screen, with the length of
// the visit and the number of posts from a [PostCounter]. When the app is a
// [Refuser] that gives a reason, the line holds that reason instead.
//
// Each app gets the [visitor.Facts] of its own session. Logs hold neither the
// addresses nor the user names of visitors, nor what they read.
package server
