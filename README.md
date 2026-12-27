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

## Configuration.

**Variables** :
- `GOGIM_DATA` environment variable : sets the path to `gogim.json`, where all repository paths are stored.
- default : `$HOME/.local/share/gogim/gogim.json`

