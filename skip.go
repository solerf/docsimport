package main

// skipDirs are directory names never descended into during a scan, at any depth:
// dependencies, build output, tool state, and repository tooling that holds templates
// and prompts rather than documentation. They are always part of Options.Ignores.
var skipDirs = []string{
	"node_modules", ".git", "vendor", ".terraform", "target", "dist", "build",
	".venv", "venv", ".bloop", ".metals", ".bsp", "public", "resources",
	".github", ".codeiq",
}
