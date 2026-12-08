// Package procgroup starts a harness in its own process group and kills the whole group, so a harness's
// children (shells, language servers, browsers) never outlive its run. Unix uses a process group; Windows uses
// a new process group and taskkill /T for the tree.
package procgroup
