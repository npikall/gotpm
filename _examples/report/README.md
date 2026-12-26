# report

A document project: you compile it, and nothing imports it. It started as `gotpm init report --doc`.

## What it shows

| File                          | gotpm feature                                        |
| ----------------------------- | ---------------------------------------------------- |
| `typst.toml`, `kind`          | A document project                                   |
| `typst.toml`, `dependencies`  | Declared dependencies, added with `gotpm add`        |
| `typst.toml`, `fonts`         | Declared fonts, added with `gotpm font add`          |
| `gotpm.lock`                  | The pinned commit of each dependency and font        |
| `typst.toml`, `compiler-pin`  | The exact compiler that `gotpm run` uses             |
| `.github/workflows/build.yml` | A reproducible build in GitHub Actions               |

## Compile it

Run these commands in this directory:

```sh
gotpm sync                  # install the pinned packages and fonts
gotpm run compile main.typ
```

`gotpm run` installs the pinned compiler when it is missing, and it finds the fonts without any
configuration. `codly` needs compiler 0.15.0 or newer. That raises the compiler floor of this
project above its own `compiler` key.

## Maintain it

```sh
gotpm check main.typ        # check that every import resolves
gotpm update main.typ       # bump the @preview imports
gotpm compiler pin          # move to the latest stable compiler
gotpm locate                # show where gotpm keeps files
```

## Change the dependencies

These commands started the lock. Both `typst.toml` and `gotpm.lock` change, so commit both.

```sh
gotpm add github.com/Dherse/codly
gotpm add github.com/npikall/gotpm//_examples/greeter -t 63eec74578941bc28724aaea962801a8f79f435d
gotpm font add "Lato"
gotpm font add "Fira Mono"
```

`greeter` lives in a subdirectory of this repository, so `//` names its package path. `-t` pins a
commit, because the newest release tag does not hold the examples yet.

`gotpm remove` and `gotpm font remove` take them away again. See
[managing dependencies](https://npikall.github.io/gotpm/guides/dependencies/).
