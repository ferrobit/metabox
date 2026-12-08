# MetaBox

![MetaBox: a trading desk with a chart and a scheme of blocks](docs/assets/social-preview.png)

MetaBox is a trading workbench for MetaTrader 5 written in Go. One desktop program collects
market data, runs robots over history and on real terminals, and shows it all as a trading desk.

- **Robots in Go.** A robot is plain Go code against the MetaTrader 5 API. The same code runs
  in a real terminal (through a DLL or over UDP) and on an emulator.
- **Terminal emulators.** An own trade server replays test data at any speed, with breakpoints
  and steps of one tick.
- **Schemes.** Trading logic drawn as a function block diagram (FBD) and run as a robot.
- **Test data.** Ticks and candles of Dukascopy, HistData, Binance, MetaTrader and a dozen more
  formats, from files, archives or the web, kept in the series database `go-series`.
- **Trading desk.** A window in the style of an IDE: charts, indicators, spectra, positions,
  themes of VS Code. Linux and Windows.

## Build

```sh
make prerequisites  # install or update the programs the build needs (Manjaro, Arch)
make                # build everything into ../metabox-build
make run            # build and open the desktop window
make up             # stop MetaBox, make (build, commit, push), start MetaBox again
make serve          # only the web server, http://localhost:8800/
make test           # Go tests
```

The programs and their groups: [docs/prerequisites.md](docs/prerequisites.md).

## Documentation

- MetaTrader 5 bridge, emulators, HTTP API, import: [docs/architecture.md](docs/architecture.md).
- Robots: [docs/robots.md](docs/robots.md). Schemes: [docs/synapse.md](docs/synapse.md).
  Positions: [docs/order.md](docs/order.md).
- Build, commits, pushes: [docs/build.md](docs/build.md).
- Interface: [docs/ui-guidelines.md](docs/ui-guidelines.md),
  [docs/ui-development.md](docs/ui-development.md), [docs/desktop.md](docs/desktop.md).
- Check stands: [docs/stands.md](docs/stands.md).

## License

Proprietary, all rights reserved: [LICENSE.md](LICENSE.md).
