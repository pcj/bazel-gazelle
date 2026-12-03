# subprocess extension

This document describes a proposed gazelle extension `subprocess` implementation
that will allow power users to implement a gazelle extension in a language other
than golang that runs as a subprocess of the main gazelle binary.

Gazelle Language Server Protocol (GLSP)

Subprocess extension authors will be responsible for providing an executable to gazelle that implements the 

## Configuration

The `subprocess` extension will offer a flag
`--gazelle_subprocess=NAME=BINARY_PATH` that will allow the end-user to register a subprocess extension implementation 


