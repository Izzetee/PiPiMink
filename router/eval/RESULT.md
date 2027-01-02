# Router M0: results

## Task 2.1: dependencies and build

Measured on 2027-01-02 in the sandbox: `linux/amd64`, 2 CPUs, 2.25 GiB memory without swap, Rust and Cargo 1.101.0,
two build jobs. Nothing here was run on arm64 or for a musl target.

### Dependencies

Source of every crate: crates.io. Direct dependencies, all with default features off. The service uses:

| Crate | Features named | Used for |
| --- | --- | --- |
| `tokio` | `net`, `rt`, `time` | runtime, listener, pause after a failed accept |
| `hyper` | `http1`, `server` | HTTP server |
| `hyper-util` | `tokio` | connects `hyper` to `tokio` streams |
| `http-body-util` | none | response body |

`pipimink-router-core` uses, since task 2.4a (the snapshot of D14, planned in D13):

| Crate | Features named | Used for |
| --- | --- | --- |
| `serde` | `derive`, `std` | the snapshot types |
| `serde_json` | `std` | parsing the snapshot |

The build measurements below are from task 2.1, before these two crates; they were not repeated. The licences below
are the `license` field of each crate, as `cargo metadata --locked` reports it.

| Crate | Version | Licence | In the `linux/amd64` build |
| --- | --- | --- | --- |
| `atomic-waker` | 1.1.2 | Apache-2.0 OR MIT | yes |
| `bytes` | 1.12.2 | MIT | yes |
| `futures-core` | 0.3.34 | MIT OR Apache-2.0 | yes |
| `http` | 1.6.0 | MIT OR Apache-2.0 | yes |
| `http-body` | 1.1.0 | MIT | yes |
| `http-body-util` | 0.1.5 | MIT | yes |
| `httparse` | 1.10.1 | MIT OR Apache-2.0 | yes |
| `httpdate` | 1.0.4 | MIT OR Apache-2.0 | yes |
| `hyper` | 1.13.1 | MIT | yes |
| `hyper-util` | 0.1.23 | MIT | yes |
| `itoa` | 1.0.19 | MIT OR Apache-2.0 | yes |
| `libc` | 0.2.192 | MIT OR Apache-2.0 | yes |
| `memchr` | 2.8.4 | Unlicense OR MIT | yes |
| `mio` | 1.2.6 | MIT | yes |
| `pin-project-lite` | 0.2.19 | Apache-2.0 OR MIT | yes |
| `proc-macro2` | 1.0.113 | MIT OR Apache-2.0 | yes |
| `quote` | 1.0.47 | MIT OR Apache-2.0 | yes |
| `serde` | 1.0.230 | MIT OR Apache-2.0 | yes |
| `serde_core` | 1.0.230 | MIT OR Apache-2.0 | yes |
| `serde_derive` | 1.0.230 | MIT OR Apache-2.0 | yes |
| `serde_json` | 1.0.158 | MIT OR Apache-2.0 | yes |
| `smallvec` | 1.16.8 | MIT OR Apache-2.0 | yes |
| `socket2` | 0.6.7 | MIT OR Apache-2.0 | yes |
| `syn` | 3.0.15 | MIT OR Apache-2.0 | yes |
| `tokio` | 1.55.1 | MIT | yes |
| `unicode-ident` | 1.0.27 | (MIT OR Apache-2.0) AND Unicode-3.0 | yes |
| `wasi` | 0.11.1+wasi-snapshot-preview1 | Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT | no, other platform |
| `windows-link` | 0.2.1 | MIT OR Apache-2.0 | no, other platform |
| `windows-link` | 0.101.0 | MIT OR Apache-2.0 | no, other platform |
| `windows-sys` | 0.61.2 | MIT OR Apache-2.0 | no, other platform |
| `zmij` | 1.0.23 | MIT | yes |

### Crates with a build script, a procedural macro or `links`

These run or link at build time (D13). There is no crate with `links` in `Cargo.lock`. One crate is a procedural
macro: `serde_derive`. Seven crates have a build script:

| Crate | Why it is there | What the build script does |
| --- | --- | --- |
| `httparse` 1.10.1 | HTTP/1 parser of `hyper` | runs `rustc --version` and reads the target features to switch on SIMD code |
| `libc` 0.2.192 | system calls of `tokio`, `mio` and `socket2` | runs `rustc --version`, through `RUSTC_WRAPPER` when that is set, and sets `cfg` flags from the target and environment variables; calls `freebsd-version` only for a FreeBSD target with `LIBC_CI` set, and `emcc` for an Emscripten target |
| `proc-macro2` 1.0.113 | token streams for `serde_derive` | runs `rustc --version` and compiles small probe files of the crate with `rustc` (through `RUSTC_WRAPPER` when set) to set `cfg` flags |
| `quote` 1.0.47 | writes the code of `serde_derive` | runs `rustc --version` and sets a `cfg` flag for old compilers |
| `serde` 1.0.230 | snapshot types | runs `rustc --version`, sets `cfg` flags and writes a small module into `OUT_DIR` |
| `serde_core` 1.0.230 | the traits of `serde` and `serde_json` | runs `rustc --version`, sets `cfg` flags and writes a small module into `OUT_DIR` |
| `serde_json` 1.0.158 | JSON parser | writes two small modules into `OUT_DIR` and sets a `cfg` flag from the target architecture |
| `zmij` 1.0.23 | number output of `serde_json` | runs `rustc --version` and sets `cfg` flags from it and `OPT_LEVEL` |
| `serde_derive` 1.0.230 | `derive(Deserialize)` | no build script; the procedural macro runs inside the compiler |

### Build memory and target size

Method: a script started the command and every 20 ms added up the resident memory of the command and all its child
processes from `/proc` ("tree peak"; shared pages count once per process, and a shorter spike can be missed). "Largest
process" is `ru_maxrss` of the finished children. Each row started after `cargo clean`.

| Command | Tree peak | Largest process | Time | `target/` |
| --- | --- | --- | --- | --- |
| `cargo build --locked` | 1192 MiB | 648 MiB | 4.9 s | 42 MiB |
| `cargo test --locked` | 1242 MiB | 649 MiB | 6.0 s | 55 MiB |
| `cargo clippy --locked --all-targets` | 1418 MiB | 605 MiB | 3.3 s | 14 MiB |
| `cargo build --locked --release` | 1222 MiB | 653 MiB | 10.9 s | 33 MiB |
| `cargo build --locked --profile dist` | 1259 MiB | 682 MiB | 10.7 s | 31 MiB |
| `scripts/router-check.sh` | 1412 MiB | 657 MiB | 20.0 s | 99 MiB |

The release binary has 1188216 bytes, the `dist` binary 874080 bytes.

### TLS: does the client need a C compiler?

The router needs a TLS client only from M2 (D14, D15), so no TLS crate is in `Cargo.lock`. Three providers for `rustls`
were built in throwaway projects outside the repository, each with `hyper-rustls` 0.27.11, `rustls` 0.23.49 and
`rustls-native-certs` 0.8.5 (certificates of the system).

"C compiler hidden": commands named `cc`, `gcc`, `clang` and the like that only fail and count their calls were put
first in `PATH`; the linker was set to the real `gcc` by its full path, so that linking still worked.

| Provider | Builds with the compiler hidden | Release build with it | Licences of the tree |
| --- | --- | --- | --- |
| `ring` 0.17.14 | no, its build script fails (3 calls) | 27.1 s, tree peak 1291 MiB, largest 713 MiB | all on the list of D13 |
| `aws-lc-rs` 1.20.0 | no, `aws-lc-sys` fails (105 calls) | 61.5 s, tree peak 1253 MiB, largest 739 MiB | all on the list of D13 |
| `rustls-graviola` 0.3.4 | yes (0 calls) | 23.7 s, tree peak 1271 MiB, largest 695 MiB | all on the list of D13 |

"All on the list" means that the licence step of the router checks accepts every crate of that tree, the build
dependencies and other platforms included; expressions with `OR` need only one accepted side.

Answer: with `ring`, the candidate proposed for M2 as the long-used choice, **yes, a C compiler is needed**. The sandbox
has one. Static musl and arm64 builds then need a C cross compiler in CI; that was not tried here.

- The `rustls-graviola` probe built natively without a call to the intercepted compiler commands, and it still used
  GCC as the linker driver. Whether it builds or runs on another target is not verified.
- By its README, `rustls-graviola` supports only `x86_64` and `aarch64` with certain CPU features (for example AVX2 and
  ADX on `x86_64`; it names Raspberry Pi 4 as not covered) and calls itself very new.
- `webpki-roots` 1.0.12 (built-in certificates) is licensed CDLA-Permissive-2.0, which is not on the list. The system
  certificates avoid it.
- The probes made one request to a closed local port. No TLS handshake was run with any provider.
