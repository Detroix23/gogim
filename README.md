# Gogim : system-wide Git repository manager.

## Use.

![Executing `gogim run` on an example set](resources/Preview_Run1.png)

To add a repository to `gogim`'s database :
```sh
gogim add <path>
```

To do a global update (fetch & pull) :
```sh
gogim run
```

## Installation.

1. Download from `Releases` the executable `gogim_v<versin>_<os>_<architecture>`.
2. Copy your file to any PATH directories, typically `~/.local/bin`, and rename it to `gogim`.
Example :
```
cp ~/Download/gogim_v1.0_fedora42_x86-64 ~/.local/bin/gogim
```
3. Run with `gogim`.

## Configuration.

**Variables** :
- `GOGIM_DATA` environment variable : sets the path to `gogim.json`, where all repository paths are stored.
- default : `$HOME/.local/share/gogim/gogim.json`
