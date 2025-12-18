# Architecture

High level architecture of Scrivener

Inpsiration:
- [go standards - project layout](https://github.com/golang-standards/project-layout)
- [Matklad's blog on Architecture.md](https://matklad.github.io/2021/02/06/ARCHITECTURE.md.html)

## Code 

### `pkg/` 

Library code that's okay to use by external applications

#### sysfs

Loads Linux Kernel Objects by scanning sysfs


