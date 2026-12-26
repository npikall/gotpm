# greeter

A package: other Typst projects import it. It started as `gotpm init greeter`.

## What it shows

| File | gotpm feature |
| --- | --- |
| `typst.toml`, `compiler` | The compiler floor |
| `typst.toml`, `compiler-pin` | The exact compiler that `gotpm run` uses |
| `typst.toml`, `fonts` | A declared font |
| `gotpm.lock` | The pinned commit and file hashes of the font |
| `typst.toml`, hooks | A thumbnail that exists only during a publish |
| `.typstignore`, `exclude` | What goes into the package |
| `.github/workflows/publish.yml` | Publishing from GitHub Actions |

## Work on it

Run these commands in this directory:

```sh
gotpm sync                      # install the pinned fonts
gotpm install --editable        # make @local/greeter:0.1.0 importable
gotpm run compile --root . docs/thumbnail.typ   # compile with the pinned compiler
gotpm check docs/thumbnail.typ  # check that every import resolves
gotpm bump minor --show-next    # preview the next version
gotpm uninstall                 # remove the installed package
```

## Publish it

```sh
gotpm config set fork.url https://github.com/you/packages   # once
gotpm publish --local
```

gotpm runs the pre-publish hook, which renders `thumbnail.png`. Then it commits
the package to your fork clone and runs the post-publish hook, which deletes the
thumbnail. `--local` stops before the push.

## Depend on it

```typst
#import "@local/greeter:0.1.0": greet
```

A project can also add it from this repository. The `//` names a package in a
subdirectory:

```sh
gotpm add github.com/npikall/gotpm//_examples/greeter -t HEAD
```

See the [authoring](https://npikall.github.io/gotpm/guides/authoring/) and
[publishing](https://npikall.github.io/gotpm/guides/publishing/) guides.
