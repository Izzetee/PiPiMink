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

`pipimink-router-eval` (task 2.5a; a measurement tool, never part of the image) uses `serde` and `serde_json` as above
and:

| Crate | Features named | Used for |
| --- | --- | --- |
| `sha2` | none | SHA-256 of the final test part (D18, planned in D13) |

The build measurements below are from task 2.1, before these two crates; they were not repeated. The licences below
are the `license` field of each crate, as `cargo metadata --locked` reports it.

| Crate | Version | Licence | In the `linux/amd64` build |
| --- | --- | --- | --- |
| `atomic-waker` | 1.1.2 | Apache-2.0 OR MIT | yes |
| `block-buffer` | 0.12.3 | MIT OR Apache-2.0 | yes |
| `cfg-if` | 1.0.5 | MIT OR Apache-2.0 | yes |
| `cpufeatures` | 0.3.2 | MIT OR Apache-2.0 | yes |
| `crypto-common` | 0.2.2 | MIT OR Apache-2.0 | yes |
| `digest` | 0.11.3 | MIT OR Apache-2.0 | yes |
| `bytes` | 1.12.2 | MIT | yes |
| `futures-core` | 0.3.34 | MIT OR Apache-2.0 | yes |
| `http` | 1.6.0 | MIT OR Apache-2.0 | yes |
| `http-body` | 1.1.0 | MIT | yes |
| `http-body-util` | 0.1.5 | MIT | yes |
| `httparse` | 1.10.1 | MIT OR Apache-2.0 | yes |
| `httpdate` | 1.0.4 | MIT OR Apache-2.0 | yes |
| `hybrid-array` | 0.4.16 | MIT OR Apache-2.0 | yes |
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
| `sha2` | 0.11.3 | MIT OR Apache-2.0 | yes |
| `smallvec` | 1.16.8 | MIT OR Apache-2.0 | yes |
| `socket2` | 0.6.7 | MIT OR Apache-2.0 | yes |
| `syn` | 3.0.15 | MIT OR Apache-2.0 | yes |
| `tokio` | 1.55.1 | MIT | yes |
| `typenum` | 1.20.1 | MIT OR Apache-2.0 | yes |
| `unicode-ident` | 1.0.27 | (MIT OR Apache-2.0) AND Unicode-3.0 | yes |
| `wasi` | 0.11.1+wasi-snapshot-preview1 | Apache-2.0 WITH LLVM-exception OR Apache-2.0 OR MIT | no, other platform |
| `windows-link` | 0.2.1 | MIT OR Apache-2.0 | no, other platform |
| `windows-link` | 0.101.0 | MIT OR Apache-2.0 | no, other platform |
| `windows-sys` | 0.61.2 | MIT OR Apache-2.0 | no, other platform |
| `zmij` | 1.0.23 | MIT | yes |

### Crates with a build script, a procedural macro or `links`

These run or link at build time (D13). There is no crate with `links` in `Cargo.lock`. One crate is a procedural
macro: `serde_derive`. Nine crates have a build script:

| Crate | Why it is there | What the build script does |
| --- | --- | --- |
| `cpufeatures` 0.3.2 | CPU detection of `sha2` | runs `rustc --print target-features` and writes a small module into `OUT_DIR` |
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

## Task 2.4a: memory of the snapshot

D8 gives the active and the next snapshot 96 MiB together. Measured in the sandbox (`linux/amd64`, glibc, release
profile of `cargo build --release`), one fresh process per case. "Growth" is the peak resident memory (`VmHWM`) minus
the resident memory before the first load (`VmRSS`); it includes the input that is being read. "Held" loads one document
first, drops its bytes, keeps the snapshot and then loads the case. The program that generated and measured the documents
was temporary and is not in the repository. arm64 and musl, whose allocator differs, were not measured.

Largest valid documents, each padded to 16 MiB; "held" holds a snapshot of the same document:

| Case | Models | Growth alone | Growth held |
| --- | --- | --- | --- |
| 2 × 64 tags of 2 characters | 20000 | 31 MiB | 45 MiB |
| 2 × 64 empty tags | 20000 | 24 MiB | 32 MiB |
| 2 × 64 tags of 64 characters | 1900 | 32 MiB | 47 MiB |
| 1 result per model | 20000 | 23 MiB | 29 MiB |
| 9 results per model | 16800 | 33 MiB | 50 MiB |
| 57 results per model | 2900 | 31 MiB | 45 MiB |
| 2 × 64 tags of 2 characters and 2 results | 18400 | 32 MiB | 47 MiB |
| model names of 200 characters, 10000 client names of 128 | 20000 | 31 MiB | 44 MiB |
| 103282 tags of 64 times `İ` and 1 result per model | 20000 | 42 MiB | 68 MiB |
| the pair of the review (below) | 20000 | 44 MiB | 72 MiB |

The pair of the review: model names are the first 20000 strings of length 1, 2 and 3 over `a-zA-Z0-9`; 100 profiles of 200
models, the first one the default; 10000 of the names also as clients; one own category; per model one result and the tag
`İ` in both lists; 102458 further strengths of 64 times `İ`, at most 63 more per model. The second document differs in one
date, and "held" loads it while the first one is held.

Rejected documents and documents with a large unknown field. "Held" holds the largest snapshot above (the first document
of the pair, 28 MiB resident):

| Case | Answer | Growth alone | Growth held |
| --- | --- | --- | --- |
| a text of 16 MiB of byte `0x7f` in place of `schema` | `text too long` | 16 MiB | 44 MiB |
| the same in place of `models` of a profile | `text too long` | 16 MiB | 44 MiB |
| one tag list of 5.6 million entries | `too many entries` | 16 MiB | 44 MiB |
| data after a large document (14 MiB) | `data after the document` | 14 MiB | 44 MiB |
| unknown list of numbers | loads | 16 MiB | 44 MiB |
| unknown string of 16 MiB with an escape | `text too long` | 32 MiB | 60 MiB |
| unknown list of texts of 1024 bytes with an escape each | loads | 16 MiB | 44 MiB |
| unknown list of objects with 20000 keys each | loads | 17 MiB | 44 MiB |
| 125 nested unknown objects with 14909 keys each | loads | 52 MiB | 79 MiB |
| 125 nested unknown objects with 14337 keys each, then a key of 2.8 MiB with an escape | `text too long` | 55 MiB | 82 MiB |

No case misses the target. The largest growth is 82 MiB, the last case while a snapshot is held: 14 MiB below the
target; the reviews measured up to 85 MiB for that case. The largest growth of an accepted document is 72 MiB in the first
table and 79 MiB in all, the case with 125 nested unknown objects that loads. A model keeps its results in one slice of
the exact length; with a map per model, its smallest node had room for 11 results. Before texts were limited to 1024
bytes, a long text in place of another type took more than 200 MiB, because the error message of `serde_json` copied it.
The nested case reached 115 MiB alone while the first pass kept every key of the enclosing objects; it keeps a hash of
each key now.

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

The lists below are of the `linux/amd64` trees.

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
- With `tokenizers` and a vocabulary of 250000 entries, the tokenizer alone is above the 224 MiB of D8. The
  SentencePiece route below needs much less.

#### SentencePiece route

Added after the owner named the SentencePiece file as the tokenizer. Same sandbox; synthetic files only.

| Crate | Result |
| --- | --- |
| `sentencepiece` 0.14.0 (`static`, C++) | out: the build of `sentencepiece-sys` fails, the sandbox has no `cmake` |
| `kitoken` 0.11.1 (`std`, `convert-sentencepiece`, `normalization`) with `rten` 0.28.0 | builds without a C compiler, reads a SentencePiece model file |

- The tree of `kitoken` with `rten` (91 crates on `linux/amd64`, 104 on all platforms) passes the licence step and needs
  no `protoc`.
- `links` (`linux/amd64`): `prettyplease` 0.2.37 and `rayon-core` 1.13.0; the tree for all platforms adds
  `wasm-bindgen-shared` 0.2.132.
- Build scripts (`linux/amd64`): `anyhow`, `crossbeam-deque`, `crossbeam-epoch`, `crossbeam-utils`, `getrandom`, `libc`,
  `prettyplease`, `proc-macro2`, `quote`, `rayon-core`, `rustix`, `sentencepiece-model` (compiles its own `.proto` files
  with `protox`), `serde_core`, `target-features`, `thiserror` 1.0.69 and 2.0.32, `typeid`. No network call was found in
  them.
- Procedural macros (`linux/amd64`): `derive_more-impl`, `logos-derive`, `miette-derive`, `multiversion-macros`, `prost-derive`,
  `thiserror-impl`.
- Clean release build: tree peak 1271 MiB, largest process 989 MiB, 175 s, `target/` 286 MiB.

One process, synthetic Unigram model of 250000 entries (4.9 MB, no character map) and synthetic int8 ONNX of 118147109
bytes:

| Step | Memory after | Peak |
| --- | --- | --- |
| tokenizer loaded (204 ms) | 56 MiB | 68 MiB |
| model loaded (96 ms) | 171 MiB | 171 MiB |
| one run of 128 tokens (41 ms) | 172 MiB | 172 MiB |

This is below the 224 MiB of D8, but it is not the real model: its attention layers, the character map of the real file
and the router itself are missing. Task 2.9 has to measure again and to compare the token ids with those of the
reference library (owner: id = piece id + 1, 0 before and 2 after the text).

#### Format

*From arithmetic on an unconfirmed vocabulary:* 250000 entries of 384 numbers of 4 bytes are already 384 MB, above the
160 MiB of D17. This excludes an FP32 export, not safetensors as a format, which can hold int8 too; no other export was
examined. The candidate the owner chose is the **int8 ONNX** file (read by `rten` or `tract-onnx`).

### Sheet

The first sheet named two candidates from memory; candidate 1 was `intfloat/multilingual-e5-small`.

### Owner's answer

The owner approved `sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2`. The values are his, read on the model
page; the sandbox cannot check the page. Sizes and checksums of the delivered files are checked under "Delivery".

| Fact | Value |
| --- | --- |
| Licence of the weights | Apache-2.0 |
| Revision | `e8f8c211226b894fcb81acc59f3b34ba3efd5f42` |
| Weights file | `onnx/model_qint8_avx512_vnni.onnx`, 118412398 bytes |
| Its SHA-256 | `783fea82d71a58179b830a4dbd2d58447e640609e98eedf9ffa12622d375a672` |
| Tokenizer file | `sentencepiece.bpe.model`, 5069051 bytes (`tokenizer.json` is not used) |
| Its SHA-256 | `cfc8146abe2a0488e9e2a0c56de7952f7c11ab059eca145a0a727afce0db2865` |
| Size together | 123481449 bytes (117.8 MiB), within 160 MiB |
| Page host | `huggingface.co` |
| File host | `us.aws.cdn.hf.co`, for both files |
| Place of delivery | the project's own container registry (see "Delivery") |

Reported by the owner from outside the sandbox (Linux, Python), not checked here: the tokenizer adds 58 MiB and the
model 134 MiB of memory; with the input cut to 128 tokens p50 is 18 ms on 2 CPUs (short prompts 3 ms), 512 tokens took
94 ms. He asks to cut the input to 128 tokens.

Also reported by him about the weights file, to be checked again in 2.9: standard ONNX only, opset 14, no custom
operator; inputs `input_ids`, `attention_mask` and `token_type_ids`; output `last_hidden_state`, of which the mean is
taken. Token ids are the piece id plus 1, with 0 before and 2 after the text.

**Task 2.8 is met:** the facts of one candidate and the place are complete.

### Owner decision of 2027-01-02: delivery

The plan was changed accordingly (`design.md` D17, `tasks.md`).

- No model host is opened and nothing is downloaded from one in the sandbox. H5 as first written is dropped; the two
  model hosts above are a record only.
- The files reach the sandbox in the pinned image and CI through the registry artifact below. The first CI run proves the
  fetch, before M1 starts. b2 and c2 may therefore win in M0.

### Delivery

Reported by the owner, not checked here:

| Fact | Value |
| --- | --- |
| Place | `ghcr.io/izzetee/pipimink-router-model`, readable without a login, tag `minilm-l12-v2-e8f8c21` |
| Manifest digest | `sha256:001293aaf779683805d556eeeda986c8885116989258b12e911d738fa672e05d` (Docker manifest v2) |
| Layer | one `tar.gz`, 78275803 bytes, `sha256:a926bef3fad9f991b278851c3f880b582b11ee05ebd557e681191ebdd79bec8d` |
| Its content | `model.onnx`, `sentencepiece.bpe.model`, `LICENSE`, `NOTICE` |
| Hosts | `ghcr.io` (anonymous token, manifest, layer); the layer redirects to `pkg-containers.githubusercontent.com`, which gets no token |
| Sandbox | the pinned image holds the four files in `/opt/models/paraphrase-multilingual-MiniLM-L12-v2/` |

Checked here on 2027-01-02: the folder is in the sandbox. Size and SHA-256 of the two model files equal the approved
values (`model.onnx` is the weights file).

| File | Bytes | SHA-256 |
| --- | --- | --- |
| `model.onnx` | 118412398 | `783fea82d71a58179b830a4dbd2d58447e640609e98eedf9ffa12622d375a672` |
| `sentencepiece.bpe.model` | 5069051 | `cfc8146abe2a0488e9e2a0c56de7952f7c11ab059eca145a0a727afce0db2865` |
| `LICENSE` | 11358 | `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30` |
| `NOTICE` | 348 | `d8dd37497a7b63310734a5e789d5539c9e4f35295864f327fc53b576f735ebbf` |

The registry was not contacted from here, so place, digests and layer are unchecked.

## Task 2.5a: evaluation report and decision rule

Run from the worktree, no network needed:

```sh
cargo run --locked --manifest-path router/Cargo.toml -p pipimink-router-eval -- accuracy
cargo run --locked --manifest-path router/Cargo.toml -p pipimink-router-eval -- quality
cargo run --locked --release --manifest-path router/Cargo.toml -p pipimink-router-eval -- report
```

`report` rewrites only the part of this file between its two markers. `report --final` is the one measurement of task
2.10 on `prompts.jsonl`: it needs a worktree without changes, applies the decision rule of D17 and records the SHA-256 of
that file.

`report` measures latency and memory itself, in the same run, and only in a release build (`cargo run --release`; any
other build leaves those columns *not measured*, and `--final` refuses it). No number is typed in by hand or read from a
file. Two runs give the same bytes apart from the measured times and memory. The gates of D8 alone:
`scripts/router-check.sh --eval`.

<!-- router-eval report: begin -->

## Evaluation report

Written by `router-eval report`; do not edit between the markers.

Part: tuning (`tune.jsonl`, 160 prompts). **This is no decision:** the rule of design D17 is applied only with `--final`.

Measured at commit: `86b3ddf81efaa4583cf68d7300f78a57253917fd`

Latency and memory were measured in this run (x86_64, 2 CPUs, GenuineIntel family 6 model 191). Latency: classify and rank with 20 candidates, inputs of 2048 and 16384 bytes, 2000 sequential runs each after 200 warm-up runs that are not counted. Peak memory: a fresh child process, 2000 runs of the larger input.

### Correct category

| Variant | Overall | de | en |
| --- | --- | --- | --- |
| (a) keywords | 52/160 (32.5 %) | 23/80 (28.8 %) | 29/80 (36.3 %) |
| (b1) self-trained model | *not measured* | *not measured* | *not measured* |
| (b2) ready-made model | *not measured* | *not measured* | *not measured* |
| (c1) keywords and b1 | *not measured* | *not measured* | *not measured* |
| (c2) keywords and b2 | *not measured* | *not measured* | *not measured* |

### Correct per category

| Variant | coding | coding-security | reasoning | summarization | instruction-following | creative-writing | factual-qa | general |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| (a) keywords | 8/20 (40.0 %) | 2/20 (10.0 %) | 1/20 (5.0 %) | 7/20 (35.0 %) | 6/20 (30.0 %) | 3/20 (15.0 %) | 5/20 (25.0 %) | 20/20 (100.0 %) |
| (b1) self-trained model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (b2) ready-made model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c1) keywords and b1 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c2) keywords and b2 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |

### Quality and difference

| Variant | Lost, mean | Lost, p95 | Left out | Difference to keywords, points | 95 % interval, points |
| --- | --- | --- | --- | --- | --- |
| (a) keywords | 0.076250 | 0.210000 | 0 | reference | reference |
| (b1) self-trained model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (b2) ready-made model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c1) keywords and b1 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c2) keywords and b2 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |

### Latency and memory

| Variant | 2 KiB p50 | 2 KiB p95 | 2 KiB maximum | 16 KiB p50 | 16 KiB p95 | 16 KiB maximum | Peak memory |
| --- | --- | --- | --- | --- | --- | --- | --- |
| (a) keywords | 0.017 ms | 0.019 ms | 0.035 ms | 0.091 ms | 0.104 ms | 0.228 ms | 5.2 MiB |
| (b1) self-trained model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (b2) ready-made model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c1) keywords and b1 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c2) keywords and b2 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |

### Size and build

| Variant | File size | Build time | Peak build memory |
| --- | --- | --- | --- |
| (a) keywords | *not measured* | *not measured* | *not measured* |
| (b1) self-trained model | *not measured* | *not measured* | *not measured* |
| (b2) ready-made model | *not measured* | *not measured* | *not measured* |
| (c1) keywords and b1 | *not measured* | *not measured* | *not measured* |
| (c2) keywords and b2 | *not measured* | *not measured* | *not measured* |

### Gates

| Variant | Latency | Memory | Licences | File rules | Delivery in M0 |
| --- | --- | --- | --- | --- | --- |
| (a) keywords | met | met | not needed | not needed | not needed |
| (b1) self-trained model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (b2) ready-made model | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c1) keywords and b1 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |
| (c2) keywords and b2 | *not measured* | *not measured* | *not measured* | *not measured* | *not measured* |

<!-- router-eval report: end -->
