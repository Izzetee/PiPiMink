# Router M0: results

## Task 2.1: dependencies and build

Measured on 2027-01-02 in the sandbox: `linux/amd64`, 2 CPUs, 2.25 GiB memory without swap, Rust and Cargo 1.101.0,
two build jobs. Nothing here was run on arm64 or for a musl target.

### Dependencies

Source of every crate: crates.io. Direct dependencies, all with default features off, all used by the service:

| Crate | Features named | Used for |
| --- | --- | --- |
| `tokio` | `net`, `rt`, `time` | runtime, listener, pause after a failed accept |
| `hyper` | `http1`, `server` | HTTP server |
| `hyper-util` | `tokio` | connects `hyper` to `tokio` streams |
| `http-body-util` | none | response body |

`pipimink-router-core` has no dependency. The licences below are the `license` field of each crate, as
`cargo metadata --locked` reports it.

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
| `mio` | 1.2.6 | MIT | yes |
| `pin-project-lite` | 0.2.19 | Apache-2.0 OR MIT | yes |
| `smallvec` | 1.16.8 | MIT OR Apache-2.0 | yes |
| `socket2` | 0.6.7 | MIT OR Apache-2.0 | yes |
| `tokio` | 1.55.1 | MIT | yes |
| `wasi` | 0.11.1+wasi-snapshot-preview1 | Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT | no, other platform |
| `windows-link` | 0.2.1 | MIT OR Apache-2.0 | no, other platform |
| `windows-link` | 0.101.0 | MIT OR Apache-2.0 | no, other platform |
| `windows-sys` | 0.61.2 | MIT OR Apache-2.0 | no, other platform |

### Crates with a build script, a procedural macro or `links`

These run or link at build time (D13). There is no procedural macro and no crate with `links` in `Cargo.lock`. Two
crates have a build script:

| Crate | Why it is there | What the build script does |
| --- | --- | --- |
| `httparse` 1.10.1 | HTTP/1 parser of `hyper` | runs `rustc --version` and reads the target features to switch on SIMD code |
| `libc` 0.2.192 | system calls of `tokio`, `mio` and `socket2` | runs `rustc --version`, through `RUSTC_WRAPPER` when that is set, and sets `cfg` flags from the target and environment variables; calls `freebsd-version` only for a FreeBSD target with `LIBC_CI` set, and `emcc` for an Emscripten target |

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

## Task 2.8: ready-made model b2

### Can the sandbox run such a model?

Measured on 2027-01-02 in throwaway projects outside the repository: `linux/amd64`, 2 CPUs, 2.25 GiB memory without
swap, Rust 1.101.0, two build jobs. No model file was downloaded and no model host was contacted; every model and
tokenizer file below was generated and is synthetic. Nothing was run on arm64 or for a musl target.

#### Crates tried

All features were off unless named. Each inference crate was built together with `tokenizers` 0.23.2 (feature
`fancy-regex`), except `candle-onnx` and `ort`. "Licences" is the licence step of the router checks over the whole tree,
all platforms.

| Crate | Licences (D13) | C compiler | Result |
| --- | --- | --- | --- |
| `tokenizers` 0.23.2 (alone) | pass | not needed | builds, reads `tokenizer.json` from a file |
| `tokenizers` 1.0.1 | fail: `colored` 3.1.1 (MPL-2.0), `xxhash-rust` 0.8.21 (BSL-1.0) | not tried | out |
| `rten` 0.28.0 (`onnx_format`, `contrib`) with `rten-tensor` | pass | not needed | builds, reads ONNX from a file |
| `tract-onnx` 0.23.12 (`transformers`) with `prost` 0.14 | pass | needed by `tract-linalg` | builds, reads ONNX from a file |
| `candle-core`, `candle-nn`, `candle-transformers` 0.11.1 | pass | not needed | builds, reads safetensors from a file |
| `candle-onnx` 0.11.1 | pass | not tried | out: the build fails, its build script needs `protoc` |
| `ort` 2.0.0-rc.15 (default features) | fail: `webpki-root-certs` 1.0.12 (CDLA-Permissive-2.0) | not built | out |

`ort` was not built. Its default feature `download-binaries` makes the build script of `ort-sys` fetch a native library
from `cdn.pyke.io` (read in its source). Using a library installed by other means was not tried.

No other build script of the `linux/amd64` trees above contains a network call (searched for addresses, HTTP clients and
commands; they start `rustc` or a C compiler).

| Clean release build (thin LTO) | Tree peak | Largest process | Time | `target/` |
| --- | --- | --- | --- | --- |
| `tokenizers` alone | 1322 MiB | 842 MiB | 67 s | 207 MiB |
| `rten` | 1781 MiB | 984 MiB | 94 s | 260 MiB |
| `candle` | 2562 MiB | 1585 MiB | 134 s | 440 MiB |
| `tract-onnx` | 2643 MiB | 1822 MiB | 354 s | 620 MiB |

Memory as in task 2.1; the tree peak counts shared pages once per process, so it can exceed the memory of the sandbox.
All four builds finished. Times vary on the shared hardware (an earlier `tract-onnx` build took 187 s).

#### Crates that run or link at build time

`links` in the four buildable trees: only `rayon-core` 1.13.0. `candle-onnx` adds `prettyplease` 0.3.2; `ort` has
`openssl-sys` 0.9.119 and `ort-sys`.

Build scripts and procedural macros of the `rten` tree with `tokenizers` (the other trees contain more):

- build scripts: `ahash`, `crossbeam-deque`, `crossbeam-epoch`, `crossbeam-utils`, `esaxx-rs` (does nothing without its
  C++ feature), `getrandom` 0.3.4 and 0.4.4, `libc`, `paste`, `proc-macro2`, `quote`, `rayon-core`, `rustversion`,
  `serde`, `serde_core`, `serde_json`, `thiserror`, `typeid`, `zerocopy`, `zmij`;
- procedural macros: `darling_macro`, `derive_builder_macro`, `macro_rules_attribute-proc_macro`, `monostate-impl`,
  `paste`, `pastey`, `proc-macro2`, `rustversion`, `serde_derive`, `thiserror-impl`.

`tract-onnx` adds build scripts of `anyhow`, `borsh`, `cpufeatures`, `erased-serde`, `filetime`, `libm`,
`matrixmultiply`, `num-traits`, `rustix`, `tract-linalg` and `walkdir`, and the macros of `borsh-derive`, `derive-new`,
`prost-derive` and `zerocopy-derive`. `candle` adds build scripts of `constant_time_eq`, `crc32fast`, `libm`,
`num-traits`, `parking_lot_core`, `pulp` and `rustix`, and the macros of `bytemuck_derive`, `dyn-stack-macros`,
`seq-macro`, `tracing-attributes`, `yoke-derive`, `zerocopy-derive`, `zerofrom-derive` and `zeroize_derive`.

All four buildable trees hold `paste` 1.0.15 through `tokenizers`. *Unconfirmed:* it may carry an "unmaintained"
advisory, which `router/deny.toml` would report in H2a; the sandbox has no advisory data.

#### Memory at run time

| What was loaded | Memory after load | Peak |
| --- | --- | --- |
| `tokenizers`: synthetic Unigram vocabulary of 250000 entries, file of 8.7 MB | 325 MiB | 333 MiB |
| `rten`: synthetic int8 ONNX, file of 97771719 bytes, one run of 16 tokens | 105 MiB | 105 MiB |
| `tract-onnx`: the same file | 116 MiB | 285 MiB |

- The synthetic ONNX files use `Gather`, `DequantizeLinear`, `DynamicQuantizeLinear`, `MatMulInteger`, `Cast`, `Mul`
  and `ReduceMean`. This does not show that a real export loads.
- `rten` refused a first file whose repeated protobuf fields were packed; `tract-onnx` read both encodings.
- `candle` wrote a BERT of 2 layers and 1000 words as safetensors (16528280 bytes), read it back and ran it.
- **The tokenizer alone is above the 224 MiB of D8.** *Unconfirmed:* the multilingual candidates have a vocabulary of
  about 250000 entries. If so, b2 and c2 are likely to miss the memory gate, which D17 requires before they may ship.
  A real tokenizer was not measured.

#### Format

*Unconfirmed, from arithmetic on an unconfirmed vocabulary:* 250000 entries of 384 numbers of 4 bytes are already
384 MB, above the 160 MiB of D17. So the file that counts would be an **int8 ONNX** file (read by `rten` or
`tract-onnx`), not a safetensors file.

### Sheet

Every entry is **unconfirmed**: ideas from memory, not looked up. Empty means not known.

| Fact | Candidate 1 | Candidate 2 |
| --- | --- | --- |
| Model | `intfloat/multilingual-e5-small` | `sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2` |
| Files | `onnx/model_qint8_avx512_vnni.onnx`, `tokenizer.json` | an int8 file in `onnx/`, `tokenizer.json` |
| Page host | `huggingface.co` | `huggingface.co` |
| File host | | |
| Size together (at most 160 MiB) | | |
| Licence of the weights | MIT | Apache-2.0 |
| Revision | | |
| SHA-256 of each file | | |
