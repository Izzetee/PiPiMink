//! The M0 rows of design D8 of router-decision-api: classify and rank in process, and the peak memory of a process
//! that does it. Every input and snapshot here is synthetic.

use std::hint::black_box;
use std::path::Path;
use std::process::Command;
use std::time::Instant;

use pipimink_router_core::classify::{Classifier, KeywordClassifier, detect_category};
use pipimink_router_core::request::{DecisionInput, InputBuilder, Role};
use pipimink_router_core::score::{Decision, decide};
use pipimink_router_core::snapshot::{Snapshot, Timestamp};

use crate::evaluate::{LABELS, fixed_test_time};
use crate::rule::{Latency, MEMORY_LIMIT_BYTES, Runtime, Variant};

/// The input sizes of D8 in bytes.
pub const SIZES: [usize; 2] = [2048, 16384];
/// Timed runs per input size, and of the memory child.
pub const RUNS: usize = 2000;
pub const WARMUP_RUNS: usize = 200;
/// The first argument of the process whose memory is measured.
pub const CHILD: &str = "memory-child";
const CANDIDATES: usize = 20;
const CHILD_LINE: &str = "peak_bytes=";
const NOT_MEASURED: &str = "not-measured";

pub type Load = fn() -> Result<Box<dyn Classifier>, String>;

/// The variants that are built. A new one is added here; the report and both commands measure each of them.
pub const VARIANTS: [(Variant, Load); 1] =
    [(Variant::Keywords, || Ok(Box::new(KeywordClassifier)))];

/// A classifier with a snapshot of 20 candidates, ready to decide.
pub struct Workload {
    classifier: Box<dyn Classifier>,
    snapshot: Snapshot,
    now: Timestamp,
}

impl Workload {
    pub fn new(load: Load) -> Result<Self, String> {
        Ok(Self {
            classifier: load()?,
            snapshot: snapshot()?,
            now: fixed_test_time()?,
        })
    }

    /// What the router does with a decision input: classify, then rank the candidates.
    pub fn decide(&self, input: &str) -> Decision<'_> {
        let detected = detect_category(input, &self.snapshot, self.classifier.as_ref());
        let document = self.snapshot.document();
        document
            .profiles
            .get(&document.default_profile)
            .map_or(Decision::NoSafeDefault, |profile| {
                decide(detected, profile, &self.snapshot, self.now)
            })
    }
}

/// 20 models with evidence in every built-in category, all in the default profile.
fn snapshot() -> Result<Snapshot, String> {
    let categories: Vec<&str> = LABELS
        .iter()
        .map(|c| c.as_str())
        .filter(|c| *c != "general")
        .collect();
    let names: Vec<String> = (0..CANDIDATES).map(|i| format!("\"m-{i:02}\"")).collect();
    let models: Vec<String> = names
        .iter()
        .enumerate()
        .map(|(i, name)| {
            let results: Vec<String> = categories
                .iter()
                .map(|category| {
                    format!(
                        "\"{category}\":{{\"score\":0.{},\"margin\":0.03,\"results\":20,\"latency_ms\":{},\
                         \"last_run_at\":\"2026-12-01T08:00:00Z\"}}",
                        70 + i,
                        1000 + 50 * i
                    )
                })
                .collect();
            format!(
                "{name}:{{\"strengths\":[\"analysis\"],\"weaknesses\":[],\"benchmarks\":{{{}}}}}",
                results.join(",")
            )
        })
        .collect();
    let categories: Vec<String> = categories.iter().map(|c| format!("\"{c}\":{{}}")).collect();
    let document = format!(
        "{{\"schema\":1,\"default_profile\":\"all\",\"profiles\":{{\"all\":{{\"models\":[{}],\
         \"default_model\":\"m-00\",\"reasoning_effort\":\"\"}}}},\"clients\":{{}},\"models\":{{{}}},\
         \"categories\":{{{}}}}}",
        names.join(","),
        models.join(","),
        categories.join(",")
    );
    Snapshot::from_bytes(document.as_bytes())
        .map_err(|_| "the synthetic snapshot is not valid".to_owned())
}

/// A decision input of exactly `size` bytes without any keyword, so the classifier searches all of it for each one.
/// The letters beyond ASCII make the folding of the text do its work too.
pub fn input(size: usize) -> DecisionInput {
    const FILLER: &str = "zab öqü vvx ";
    let mut text = FILLER.repeat(size / FILLER.len());
    text.push_str(&"z".repeat(size - text.len()));
    let mut input = InputBuilder::new();
    input.push(Role::User, [text]);
    input.finish()
}

/// p50, p95 by nearest rank and the maximum, each rounded up to whole microseconds.
pub fn summary(nanos: &mut [u128]) -> Option<Latency> {
    nanos.sort_unstable();
    let at = |percent: usize| {
        let rank = (percent * nanos.len()).div_ceil(100);
        let value = nanos.get(rank.checked_sub(1)?)?;
        u64::try_from(value.div_ceil(1000)).ok()
    };
    Some(Latency {
        p50_us: at(50)?,
        p95_us: at(95)?,
        max_us: at(100)?,
    })
}

fn latency_of(workload: &Workload, size: usize) -> Result<Latency, String> {
    let input = input(size);
    let decide = || {
        black_box(workload.decide(black_box(input.as_str())));
    };
    for _ in 0..WARMUP_RUNS {
        decide();
    }
    let mut nanos: Vec<u128> = (0..RUNS)
        .map(|_| {
            let start = Instant::now();
            decide();
            start.elapsed().as_nanos()
        })
        .collect();
    summary(&mut nanos).ok_or_else(|| "no time was measured".to_owned())
}

fn met(variant: Variant, sizes: &[Latency; 2]) -> bool {
    sizes.iter().all(|l| l.within(variant))
}

/// D8: the hardware is shared, so a run that misses the limit is repeated once, and the second one counts.
pub fn repeated_once(
    variant: Variant,
    mut measure: impl FnMut() -> [Latency; 2],
) -> ([Latency; 2], bool) {
    let first = measure();
    if met(variant, &first) {
        (first, false)
    } else {
        (measure(), true)
    }
}

/// Both sizes of a variant, and whether the run was repeated.
pub fn latency(variant: Variant, load: Load) -> Result<([Latency; 2], bool), String> {
    let workload = Workload::new(load)?;
    let [small, large] = SIZES;
    let mut error = None;
    let (sizes, repeated) = repeated_once(variant, || {
        match latency_of(&workload, small).and_then(|s| Ok([s, latency_of(&workload, large)?])) {
            Ok(sizes) => sizes,
            Err(message) => {
                error = Some(message);
                [Latency {
                    p50_us: u64::MAX,
                    p95_us: u64::MAX,
                    max_us: u64::MAX,
                }; 2]
            }
        }
    });
    error.map_or(Ok((sizes, repeated)), Err)
}

fn milliseconds(us: u64) -> String {
    format!("{}.{:03} ms", us / 1000, us % 1000)
}

fn mebibytes(bytes: u64) -> String {
    format!("{:.1} MiB", bytes as f64 / f64::from(1 << 20))
}

fn verdict(met: bool) -> &'static str {
    if met { "ok" } else { "FAIL" }
}

/// One line per input size, and whether both are met.
pub fn latency_lines(variant: Variant, sizes: &[Latency; 2], repeated: bool) -> (String, bool) {
    let note = if repeated {
        ", repeated once after a missed limit"
    } else {
        ""
    };
    let text = SIZES
        .iter()
        .zip(sizes)
        .map(|(size, l)| {
            format!(
                "{}: {} KiB p50 {}, p95 {}, maximum {}, {RUNS} sequential runs after {WARMUP_RUNS} warm-up runs \
                 that are not counted, limit p95 < {}{note}: {}\n",
                variant.name(),
                size / 1024,
                milliseconds(l.p50_us),
                milliseconds(l.p95_us),
                milliseconds(l.max_us),
                milliseconds(variant.p95_limit_us()),
                verdict(l.within(variant)),
            )
        })
        .collect();
    (text, met(variant, sizes))
}

/// The line of the memory gate. A value that is not measured does not meet it.
pub fn memory_line(variant: Variant, peak_bytes: Option<u64>) -> (String, bool) {
    let runtime = Runtime {
        peak_memory_bytes: peak_bytes,
        ..Runtime::default()
    };
    let passed = runtime.memory_met() == Some(true);
    let text = format!(
        "{}: peak memory {}, fresh process, {RUNS} sequential runs of the {} KiB input, limit at most {}: {}\n",
        variant.name(),
        peak_bytes.map_or_else(|| "not measured".to_owned(), mebibytes),
        SIZES[1] / 1024,
        mebibytes(MEMORY_LIMIT_BYTES),
        verdict(passed),
    );
    (text, passed)
}

/// `VmHWM` of `/proc/<pid>/status`: the peak of this program alone, as the kernel resets it at `exec`.
pub fn parse_vm_hwm(status: &str) -> Option<u64> {
    let value = status.lines().find_map(|l| l.strip_prefix("VmHWM:"))?;
    let kibibytes: u64 = value.trim().strip_suffix(" kB")?.trim().parse().ok()?;
    kibibytes.checked_mul(1024).filter(|b| *b > 0)
}

/// The work of the child: load, decide the 16 KiB input 2000 times, print the own peak.
pub fn child(name: &str) -> Result<String, String> {
    let (_, load) = VARIANTS
        .iter()
        .find(|(v, _)| v.name() == name)
        .ok_or("this variant is not built")?;
    let workload = Workload::new(*load)?;
    let input = input(SIZES[1]);
    for _ in 0..RUNS {
        black_box(workload.decide(black_box(input.as_str())));
    }
    let peak = std::fs::read_to_string("/proc/self/status")
        .ok()
        .and_then(|status| parse_vm_hwm(&status));
    Ok(format!(
        "{CHILD_LINE}{}\n",
        peak.map_or_else(|| NOT_MEASURED.to_owned(), |p| p.to_string())
    ))
}

/// Exactly the one line of the child; `None` when it could not read its peak.
pub fn parse_child(output: &[u8]) -> Result<Option<u64>, String> {
    let error = || "the memory child printed something unexpected".to_owned();
    let value = std::str::from_utf8(output)
        .ok()
        .and_then(|text| text.strip_prefix(CHILD_LINE)?.strip_suffix('\n'))
        .ok_or_else(error)?;
    if value == NOT_MEASURED {
        return Ok(None);
    }
    if !value.bytes().all(|b| b.is_ascii_digit()) {
        return Err(error());
    }
    value
        .parse()
        .ok()
        .filter(|bytes| *bytes > 0)
        .map(Some)
        .ok_or_else(error)
}

/// The peak of a fresh process of `program`, which is this tool.
pub fn peak_memory(program: &Path, variant: Variant) -> Result<Option<u64>, String> {
    let output = Command::new(program)
        .args([CHILD, variant.name()])
        .output()
        .map_err(|_| "the memory child cannot be started".to_owned())?;
    if !output.status.success() {
        return Err("the memory child failed".to_owned());
    }
    if !output.stderr.is_empty() {
        return Err("the memory child printed something unexpected".to_owned());
    }
    parse_child(&output.stdout)
}

/// Latency and memory of a built variant.
pub fn runtime(program: &Path, variant: Variant) -> Result<Runtime, String> {
    let (_, load) = VARIANTS
        .iter()
        .find(|(v, _)| *v == variant)
        .ok_or("this variant is not built")?;
    let (sizes, latency_repeated) = latency(variant, *load)?;
    Ok(Runtime {
        latency: Some(sizes),
        latency_repeated,
        peak_memory_bytes: peak_memory(program, variant)?,
        ..Runtime::default()
    })
}

/// The CPU as `/proc/cpuinfo` names it. The text goes into a Markdown file, so only plain characters stay.
pub fn cpu_name(cpuinfo: &str, architecture: &str, cpus: usize) -> String {
    let field = |name: &str| {
        cpuinfo.lines().find_map(|line| {
            let (key, value) = line.split_once(':')?;
            let value = value.trim();
            (key.trim() == name && !value.is_empty() && value != "unknown").then_some(value)
        })
    };
    let model = field("model name")
        .map(str::to_owned)
        .or_else(|| {
            Some(format!(
                "{} family {} model {}",
                field("vendor_id")?,
                field("cpu family")?,
                field("model")?
            ))
        })
        .or_else(|| {
            Some(format!(
                "implementer {} part {}",
                field("CPU implementer")?,
                field("CPU part")?
            ))
        })
        .unwrap_or_else(|| "name not known".to_owned());
    let model: String = model
        .chars()
        .filter(|c| (c.is_ascii_graphic() || *c == ' ') && !"|`<>[]*".contains(*c))
        .take(100)
        .collect();
    format!("{architecture}, {cpus} CPUs, {model}")
}

/// The CPU of this run.
pub fn this_cpu() -> String {
    cpu_name(
        &std::fs::read_to_string("/proc/cpuinfo").unwrap_or_default(),
        std::env::consts::ARCH,
        std::thread::available_parallelism().map_or(0, std::num::NonZero::get),
    )
}
