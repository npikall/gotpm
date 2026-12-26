// Declared dependencies: pinned in gotpm.lock, installed by `gotpm sync`.
#import "@gotpm/codly:2.0.0" as codly
#import "@gotpm/greeter:0.1.0": greet
// A Universe package: the compiler downloads it, `gotpm update` bumps it.
#import "@preview/oxifmt:1.0.0": strfmt

// Both fonts are declared in typst.toml.
#set text(font: "Lato")
#show raw: set text(font: "Fira Mono")
#show raw.where(block: true): codly.new

= Report

#greet("World")

#strfmt("This report has {} fonts and {} dependencies.", 2, 2)

```sh
gotpm sync
gotpm run compile main.typ
```
