//! The generated part of `router/eval/RESULT.md`: its text and the replacement between the two markers.

use std::collections::BTreeMap;
use std::io::Write;
use std::path::Path;

use crate::evaluate::{LABELS, LANGS, Tally};
use crate::measure::SIZES;
use crate::rule::{MEMORY_LIMIT_BYTES, Measured, Variant, Verdict, apply};

pub const BEGIN: &str = "<!-- router-eval report: begin -->";
pub const END: &str = "<!-- router-eval report: end -->";
/// The line of a final report that holds the checksum of the test part.
pub const SHA_LINE: &str = "SHA-256 of `prompts.jsonl`: `";
const NOT_MEASURED: &str = "*not measured*";

pub enum Part {
    Tuning,
    /// The final test part with the SHA-256 of its file.
    Final {
        sha256: String,
    },
}

/// The byte range between the marker lines. Each marker must be there once, as a line of its own, in order.
pub fn section(file: &[u8]) -> Result<std::ops::Range<usize>, String> {
    let error =
        || "RESULT.md: the two report markers must each be one line, once, in order".to_owned();
    let (mut begin, mut end, mut at) = (None, None, 0);
    for line in file.split_inclusive(|b| *b == b'\n') {
        let start = at;
        at += line.len();
        let text = line.strip_suffix(b"\n").unwrap_or(line);
        let text = text.strip_suffix(b"\r").unwrap_or(text);
        for (marker, found, position) in [(BEGIN, &mut begin, at), (END, &mut end, start)] {
            let holds = text.windows(marker.len()).any(|w| w == marker.as_bytes());
            if holds && (text != marker.as_bytes() || found.replace(position).is_some()) {
                return Err(error());
            }
        }
    }
    match (begin, end) {
        // A begin marker without a line feed would leave the new part on its line.
        (Some(begin), Some(end)) if begin <= end => Ok(begin..end),
        _ => Err(error()),
    }
}

/// The file with `body` between the markers and every other byte as it was.
pub fn replace_section(file: &[u8], body: &str) -> Result<Vec<u8>, String> {
    let range = section(file)?;
    if body.contains(BEGIN) || body.contains(END) {
        return Err("the report holds a marker".to_owned());
    }
    let mut new = file.to_vec();
    new.splice(range, body.bytes());
    Ok(new)
}

/// Writes a new file beside `path` and renames it over `path`, so the old bytes stay until the new ones are whole.
pub fn replace_file(path: &Path, bytes: &[u8]) -> std::io::Result<()> {
    let mut beside = path.as_os_str().to_owned();
    beside.push(".new");
    let mut file = std::fs::File::create_new(&beside)?;
    let written = file
        .write_all(bytes)
        .and_then(|()| file.sync_all())
        .and_then(|()| std::fs::rename(&beside, path));
    if written.is_err() {
        // The first error is the one to report.
        let _ = std::fs::remove_file(&beside);
    }
    written
}

/// Why a report could not be written over RESULT.md.
pub fn write_error(error: &std::io::Error) -> String {
    let file = "router/eval/RESULT.md";
    if error.kind() == std::io::ErrorKind::AlreadyExists {
        format!(
            "{file} cannot be written: RESULT.md.new is left over from an earlier run; remove it"
        )
    } else {
        format!("{file} cannot be written ({})", error.kind())
    }
}

fn share(tally: Tally) -> String {
    let (correct, total) = (u64::from(tally.correct), u64::from(tally.total));
    match (1000 * correct + total / 2).checked_div(total) {
        Some(p) => format!("{correct}/{total} ({}.{} %)", p / 10, p % 10),
        None => NOT_MEASURED.to_owned(),
    }
}

/// A difference of counts among `n` prompts in percentage points.
fn points(count: i64, n: u32) -> String {
    format!("{:+.1}", 100.0 * count as f64 / f64::from(n))
}

fn lost(value: f64) -> String {
    format!("{value:.6}")
}

/// Rounded up to whole microseconds. Only for display: the gates compare nanoseconds.
pub fn milliseconds(ns: u64) -> String {
    let us = ns.div_ceil(1000);
    format!("{}.{:03} ms", us / 1000, us % 1000)
}

/// A p95 less than a microsecond from its limit shows every nanosecond, so that it does not contradict the verdict.
pub fn p95_text(variant: Variant, ns: u64) -> String {
    if ns.abs_diff(variant.p95_limit_us() * 1000) < 1000 {
        format!("{}.{:06} ms", ns / 1_000_000, ns % 1_000_000)
    } else {
        milliseconds(ns)
    }
}

pub fn mebibytes(bytes: u64) -> String {
    format!("{:.1} MiB", bytes as f64 / f64::from(1 << 20))
}

fn gate(met: Option<bool>) -> String {
    match met {
        Some(true) => "met",
        Some(false) => "not met",
        None => NOT_MEASURED,
    }
    .to_owned()
}

/// A table with one row per variant. A variant without measurement has *not measured* in every cell.
fn table(
    text: &mut String,
    title: &str,
    columns: &[String],
    measured: &BTreeMap<Variant, Measured>,
    cells: impl Fn(Variant, &Measured) -> Vec<String>,
) {
    text.push_str(&format!(
        "\n### {title}\n\n| Variant | {} |\n",
        columns.join(" | ")
    ));
    text.push_str(&format!("|{}\n", " --- |".repeat(columns.len() + 1)));
    for variant in Variant::ALL {
        let row = measured.get(&variant).map_or_else(
            || vec![NOT_MEASURED.to_owned(); columns.len()],
            |m| cells(variant, m),
        );
        text.push_str(&format!("| {} | {} |\n", variant.label(), row.join(" | ")));
    }
}

fn names(columns: &[&str]) -> Vec<String> {
    columns.iter().map(|c| (*c).to_owned()).collect()
}

fn or_not_measured<T>(value: Option<T>, format: impl Fn(T) -> String) -> String {
    value.map_or_else(|| NOT_MEASURED.to_owned(), format)
}

/// The decision of the rule in one line. The rule lets keywords ship on the floor alone, but D8 and D17 send a
/// latency or memory gate that they miss to the owner, so the line says so.
pub fn decision(verdict: &Verdict, measured: &BTreeMap<Variant, Measured>) -> String {
    let Some(variant) = verdict.choice else {
        return "Decision: stop and ask the owner; no variant may ship".to_owned();
    };
    let mut line = format!("Decision: {}", variant.label());
    if variant == Variant::Keywords
        && let Some(keywords) = measured.get(&variant)
    {
        let open = open_gates(variant, keywords);
        if !open.is_empty() {
            line.push_str(&format!(
                "; the owner must decide (D8): {}",
                open.join(", ")
            ));
        }
    }
    line
}

/// The latency and memory gates that are missed or not measured, with their values.
fn open_gates(variant: Variant, m: &Measured) -> Vec<String> {
    let mut open = Vec::new();
    match m.runtime.latency {
        None => open.push("latency not measured".to_owned()),
        Some(sizes) => {
            let missed: Vec<String> = SIZES
                .iter()
                .zip(sizes)
                .filter(|(_, l)| !l.within(variant))
                .map(|(size, l)| format!("{} KiB p95 {}", size / 1024, p95_text(variant, l.p95_ns)))
                .collect();
            if !missed.is_empty() {
                open.push(format!(
                    "latency not met ({}, limit p95 < {})",
                    missed.join(", "),
                    milliseconds(variant.p95_limit_us() * 1000)
                ));
            }
        }
    }
    match m.runtime.peak_memory_bytes {
        None => open.push("memory not measured".to_owned()),
        Some(bytes) if m.memory_met() != Some(true) => open.push(format!(
            "memory not met (peak {}, {bytes} bytes, limit at most {})",
            mebibytes(bytes),
            mebibytes(MEMORY_LIMIT_BYTES)
        )),
        Some(_) => {}
    }
    open
}

/// The text between the markers. `runtime_note` says how latency and memory were measured, or why not.
pub fn render(
    part: &Part,
    commit: &str,
    runtime_note: Option<&str>,
    measured: &BTreeMap<Variant, Measured>,
) -> String {
    let mut text = String::from("\n## Evaluation report\n\n");
    text.push_str("Written by `router-eval report`; do not edit between the markers.\n\n");
    let prompts = measured
        .get(&Variant::Keywords)
        .map_or(0, |m| m.shares.overall.total);
    match part {
        Part::Tuning => text.push_str(&format!(
            "Part: tuning (`tune.jsonl`, {prompts} prompts). **This is no decision:** the rule of design D17 is \
             applied only with `--final`.\n"
        )),
        Part::Final { sha256 } => {
            let verdict = apply(measured);
            text.push_str(&format!(
                "Part: final test (`prompts.jsonl`, {prompts} prompts).\n\n{SHA_LINE}{sha256}`\n\n**{}**\n",
                decision(&verdict, measured)
            ));
            if !verdict.unmet.values().all(Vec::is_empty) {
                text.push_str("\nConditions not met (for keywords only the floor blocks):\n\n");
                for (variant, unmet) in verdict.unmet.iter().filter(|(_, u)| !u.is_empty()) {
                    let unmet: Vec<_> = unmet.iter().map(|c| c.as_str()).collect();
                    text.push_str(&format!("- {}: {}\n", variant.label(), unmet.join(", ")));
                }
            }
        }
    }
    text.push_str(&format!("\nMeasured at commit: `{commit}`\n"));
    if let Some(note) = runtime_note {
        text.push_str(&format!("\n{note}\n"));
    }

    let mut columns = names(&["Overall"]);
    columns.extend(LANGS.map(str::to_owned));
    table(&mut text, "Correct category", &columns, measured, |_, m| {
        std::iter::once(m.shares.overall)
            .chain(m.shares.languages)
            .map(share)
            .collect()
    });
    let columns = LABELS.map(|c| c.as_str().to_owned());
    table(
        &mut text,
        "Correct per category",
        &columns,
        measured,
        |_, m| m.shares.categories.map(share).to_vec(),
    );
    let columns = names(&[
        "Lost, mean",
        "Lost, p95",
        "Left out",
        "Difference to keywords, points",
        "95 % interval, points",
    ]);
    table(
        &mut text,
        "Quality and difference",
        &columns,
        measured,
        |variant, m| {
            let mut row = vec![
                or_not_measured(m.quality.and_then(|q| q.mean()), lost),
                or_not_measured(m.quality.and_then(|q| q.p95()), lost),
                or_not_measured(m.quality, |q| q.left_out.to_string()),
            ];
            if variant == Variant::Keywords {
                row.extend(names(&["reference", "reference"]));
            } else {
                let paired = measured
                    .get(&Variant::Keywords)
                    .and_then(|k| m.paired_with(k));
                row.push(or_not_measured(paired, |p| points(p.difference(), p.n())));
                row.push(or_not_measured(paired.map(|p| p.interval()), |i| {
                    format!("{} to {}", points(i.low, i.n), points(i.high, i.n))
                }));
            }
            row
        },
    );
    let columns = names(&[
        "2 KiB p50",
        "2 KiB p95",
        "2 KiB maximum",
        "16 KiB p50",
        "16 KiB p95",
        "16 KiB maximum",
        "Peak memory",
    ]);
    table(
        &mut text,
        "Latency and memory",
        &columns,
        measured,
        |variant, m| {
            let mut row = match m.runtime.latency {
                Some(sizes) => sizes
                    .iter()
                    .flat_map(|l| {
                        [
                            milliseconds(l.p50_ns),
                            p95_text(variant, l.p95_ns),
                            milliseconds(l.max_ns),
                        ]
                    })
                    .collect(),
                None => vec![NOT_MEASURED.to_owned(); 6],
            };
            row.push(or_not_measured(m.runtime.peak_memory_bytes, mebibytes));
            row
        },
    );
    let columns = names(&["File size", "Build time", "Peak build memory"]);
    table(&mut text, "Size and build", &columns, measured, |_, m| {
        vec![
            or_not_measured(m.runtime.file_bytes, mebibytes),
            or_not_measured(m.runtime.build_seconds, |s| format!("{s} s")),
            or_not_measured(m.runtime.build_peak_bytes, mebibytes),
        ]
    });
    let columns = names(&[
        "Latency",
        "Memory",
        "Licences",
        "File rules",
        "Delivery in M0",
    ]);
    table(&mut text, "Gates", &columns, measured, |variant, m| {
        let not_needed = || "not needed".to_owned();
        let local = variant != Variant::Keywords;
        vec![
            gate(m.latency_met(variant)),
            gate(m.memory_met()),
            if local {
                gate(m.licences)
            } else {
                not_needed()
            },
            if local { gate(m.files) } else { not_needed() },
            if variant.needs_delivery() {
                gate(m.delivery)
            } else {
                not_needed()
            },
        ]
    });
    text.push('\n');
    text
}
