# Aether SigmaOS shell plugins

Native `sigmaos-shell` overlays for selecting wallpapers and Aether blueprints. Both use SigmaOS shell colors and call the headless `aether` CLI, so the Aether GUI does not need to be open.

## Install

From the repository root:

```bash
make install-sigmaos-plugins
```

## Open

```bash
sigmaos-shell shell toggle aether.wallpapers '{}'
sigmaos-shell shell toggle aether.blueprints '{}'
```

## Validate

```bash
sigmaos plugin validate contrib/quickshell/wallpapers
sigmaos plugin validate contrib/quickshell/blueprints
qmllint -I /usr/share/sigmaos/shell contrib/quickshell/wallpapers/*.qml
qmllint -I /usr/share/sigmaos/shell contrib/quickshell/blueprints/*.qml
```

See [the shell plugin guide](../../docs/quickshell.md) for keybinds, controls, and troubleshooting.
