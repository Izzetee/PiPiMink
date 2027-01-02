//! Evaluation of the router variants (design D17 and D18 of router-decision-api). It reads files of the repository,
//! asks Git about the worktree, starts itself to measure memory and opens no connection. No output holds the text of a
//! prompt.

pub mod evaluate;
pub mod measure;
pub mod prompts;
pub mod report;
pub mod rule;
pub mod stats;

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::process::Command;

use pipimink_router_core::classify::{Classifier, KeywordClassifier};
use pipimink_router_core::snapshot::Snapshot;
use sha2::{Digest, Sha256};

use crate::evaluate::{Evaluation, LABELS, LANGS, evaluate};
use crate::measure::{
    CHILD, RUNS, SIZES, VARIANTS, WARMUP_RUNS, child, latency, latency_lines, memory_line,
    peak_memory, this_cpu,
};
use crate::prompts::parse_prompts;
use crate::report::{
    Part, SHA_LINE, decision, render, replace_file, replace_section, section, write_error,
};
use crate::rule::{Measured, Runtime, Variant, apply};

const MODELS: &str = "router/testdata/eval/models.json";
const TUNING: &str = "router/testdata/eval/tune.jsonl";
/// The final test part. Only `report --final` opens it.
const FINAL: &str = "router/testdata/eval/prompts.jsonl";
const RESULT: &str = "router/eval/RESULT.md";
const USAGE: &str = "usage: router-eval accuracy | quality | latency | memory | report [--final]";

/// The running program, as far as measuring needs to know it.
pub struct Build {
    /// D8 measures the release build: any other passes no gate and fills no time into a report.
    pub release: bool,
    /// This tool, started again for the memory measurement.
    pub program: PathBuf,
    /// Measures latency and memory of a variant, `measure::runtime` outside tests.
    pub runtime: fn(&Path, Variant) -> Result<Runtime, String>,
}

pub struct Output {
    pub text: String,
    /// `false` when a gate of the command is not met.
    pub passed: bool,
}

fn done(text: String) -> Output {
    Output { text, passed: true }
}

/// Runs one command in the repository that holds `directory`. `latency` and `memory` need no repository.
pub fn run(arguments: &[String], directory: &Path, build: &Build) -> Result<Output, String> {
    let arguments: Vec<&str> = arguments.iter().map(String::as_str).collect();
    let root =
        || git(directory, &["rev-parse", "--show-toplevel"]).map(|r| PathBuf::from(r.trim_end()));
    match arguments.as_slice() {
        ["latency"] => latency_command(build),
        ["memory"] => memory_command(build),
        [CHILD, variant] => child(variant).map(done),
        ["accuracy"] => Ok(done(accuracy(&tuning(&root()?)?))),
        ["quality"] => Ok(done(quality(&tuning(&root()?)?))),
        ["report"] => write_report(&root()?, false, build).map(done),
        ["report", "--final"] => write_report(&root()?, true, build).map(done),
        _ => Err(USAGE.to_owned()),
    }
}

fn debug_build(command: &str) -> Output {
    Output {
        text: format!(
            "{command}: debug build, D8 measures the release build, nothing measured: FAIL\n"
        ),
        passed: false,
    }
}

fn latency_command(build: &Build) -> Result<Output, String> {
    if !build.release {
        return Ok(debug_build("latency"));
    }
    let mut output = done(format!("CPU: {}\n", this_cpu()));
    for (variant, load) in VARIANTS {
        let (sizes, repeated) = latency(variant, load)?;
        let (text, passed) = latency_lines(variant, &sizes, repeated);
        output.text.push_str(&text);
        output.passed &= passed;
    }
    Ok(output)
}

fn memory_command(build: &Build) -> Result<Output, String> {
    if !build.release {
        return Ok(debug_build("memory"));
    }
    let mut output = done(String::new());
    for (variant, _) in VARIANTS {
        let (text, passed) = memory_line(variant, peak_memory(&build.program, variant)?);
        output.text.push_str(&text);
        output.passed &= passed;
    }
    Ok(output)
}

fn git(root: &Path, arguments: &[&str]) -> Result<String, String> {
    let mut command = Command::new("git");
    // Inside a hook these would point at another repository.
    for name in [
        "GIT_DIR",
        "GIT_WORK_TREE",
        "GIT_INDEX_FILE",
        "GIT_COMMON_DIR",
    ] {
        command.env_remove(name);
    }
    // No command writes the index or starts a file system monitor of the configuration.
    let output = command
        .args(["--no-optional-locks", "-c", "core.fsmonitor=false"])
        .arg("-C")
        .arg(root)
        .args(arguments)
        .output()
        .map_err(|_| "git cannot be run".to_owned())?;
    if !output.status.success() {
        return Err(format!("git {} failed", arguments.first().unwrap_or(&"")));
    }
    Ok(String::from_utf8_lossy(&output.stdout).into_owned())
}

fn read(root: &Path, file: &str) -> Result<Vec<u8>, String> {
    std::fs::read(root.join(file)).map_err(|_| format!("{file} cannot be read"))
}

/// A variant over one prompt file.
fn evaluation(
    root: &Path,
    file: &str,
    content: Vec<u8>,
    classifier: &dyn Classifier,
) -> Result<Evaluation, String> {
    let snapshot = Snapshot::from_bytes(&read(root, MODELS)?)
        .map_err(|_| format!("{MODELS} is not a valid snapshot"))?;
    let content = String::from_utf8(content).map_err(|_| format!("{file} is not UTF-8"))?;
    evaluate(&snapshot, &parse_prompts(&content)?, classifier)
}

fn tuning(root: &Path) -> Result<Evaluation, String> {
    evaluation(root, TUNING, read(root, TUNING)?, &KeywordClassifier)
}

fn accuracy(evaluation: &Evaluation) -> String {
    let shares = evaluation.shares();
    let mut text = format!(
        "tuning part, keywords\noverall {}/{}\n",
        shares.overall.correct, shares.overall.total
    );
    let names = LABELS.iter().map(|c| c.as_str()).chain(LANGS);
    for (name, tally) in names.zip(shares.categories.iter().chain(&shares.languages)) {
        text.push_str(&format!("{name} {}/{}\n", tally.correct, tally.total));
    }
    for outcome in evaluation.outcomes.iter().filter(|o| !o.correct) {
        text.push_str(&format!(
            "wrong {}: expected {}, got {}\n",
            outcome.id,
            outcome.category.as_str(),
            outcome.detected
        ));
    }
    text
}

fn quality(evaluation: &Evaluation) -> String {
    let quality = evaluation.quality();
    let shown =
        |value: Option<f64>| value.map_or_else(|| "not measured".to_owned(), |v| format!("{v:.6}"));
    let mut text = format!(
        "tuning part, keywords\nmean {}\np95 {}\ncounted {}\nleft out {}\n",
        shown(quality.mean()),
        shown(quality.p95()),
        quality.counted,
        quality.left_out
    );
    for outcome in &evaluation.outcomes {
        if let Some(lost) = outcome.lost.filter(|l| *l > 0.0) {
            text.push_str(&format!("lost {} {lost:.6}\n", outcome.id));
        }
    }
    text
}

/// The commit that the report names. `--final` refuses anything that differs from it.
fn commit(root: &Path, last: bool) -> Result<String, String> {
    let head = git(root, &["rev-parse", "HEAD"])?.trim_end().to_owned();
    let mut status = vec!["status", "--porcelain", "--untracked-files=all"];
    if !last {
        // The report's own output does not count, so that a second run writes the same bytes,
        // apart from measured times and memory.
        // The test part is left out because Git reads a file whose stored times are stale.
        status.extend([
            "--",
            ".",
            ":(exclude)router/eval/RESULT.md",
            ":(exclude)router/testdata/eval/prompts.jsonl",
        ]);
    }
    // A lower-case tag or `S` marks a file whose changes Git does not look at.
    let hidden = git(root, &["ls-files", "-v"])?
        .lines()
        .any(|l| l.starts_with(|c: char| c.is_ascii_lowercase() || c == 'S'));
    if !hidden && git(root, &status)?.is_empty() {
        Ok(head)
    } else if last {
        Err("--final needs a worktree without changes".to_owned())
    } else {
        Ok(format!("{head} (with changes)"))
    }
}

fn write_report(root: &Path, last: bool, build: &Build) -> Result<String, String> {
    if last && !build.release {
        return Err("--final needs a release build (cargo run --release)".to_owned());
    }
    // A link on the way would write the report somewhere else.
    let mut directories: Vec<&Path> = Path::new(RESULT).ancestors().skip(1).collect();
    directories.reverse();
    for directory in directories.iter().filter(|d| !d.as_os_str().is_empty()) {
        if std::fs::symlink_metadata(root.join(directory)).is_ok_and(|m| m.is_symlink()) {
            return Err(format!("{} is a symbolic link", directory.display()));
        }
    }
    if !std::fs::symlink_metadata(root.join(RESULT)).is_ok_and(|m| m.is_file()) {
        return Err(format!("{RESULT} is not a regular file"));
    }
    let file = read(root, RESULT)?;
    let old = String::from_utf8_lossy(file.get(section(&file)?).unwrap_or_default()).into_owned();
    let recorded = old
        .lines()
        .find_map(|l| l.strip_prefix(SHA_LINE)?.strip_suffix('`'));
    if !last && recorded.is_some() {
        return Err(
            "RESULT.md holds the final report; the tuning part does not replace it".to_owned(),
        );
    }
    let commit = commit(root, last)?;
    let (part, prompts, source) = if last {
        // An ignored file would pass the check above without being part of the commit.
        git(root, &["ls-files", "--error-unmatch", "--", MODELS, FINAL])?;
        let content = read(root, FINAL)?;
        let sha256: String = Sha256::digest(&content)
            .iter()
            .map(|b| format!("{b:02x}"))
            .collect();
        if recorded.is_some_and(|r| r != sha256) {
            return Err(format!(
                "the SHA-256 of {FINAL} is not the one in {RESULT}: the result is invalid"
            ));
        }
        (Part::Final { sha256 }, content, FINAL)
    } else {
        (Part::Tuning, read(root, TUNING)?, TUNING)
    };
    let mut measured = BTreeMap::new();
    for (variant, load) in VARIANTS {
        let evaluation = evaluation(root, source, prompts.clone(), load()?.as_ref())?;
        let mut values = Measured::new(evaluation.shares());
        values.quality = Some(evaluation.quality());
        if build.release {
            values.runtime = (build.runtime)(&build.program, variant)?;
        }
        measured.insert(variant, values);
    }
    let note = runtime_note(build.release, &measured);

    let new = replace_section(&file, &render(&part, &commit, Some(&note), &measured))?;
    replace_file(&root.join(RESULT), &new).map_err(|error| write_error(&error))?;
    Ok(match part {
        Part::Tuning => format!("{RESULT}: report on the tuning part written; no decision\n"),
        Part::Final { sha256 } => format!(
            "{RESULT}: final report written\n{SHA_LINE}{sha256}`\n{}\n",
            decision(&apply(&measured), &measured)
        ),
    })
}

/// Says how latency and memory were measured, and claims nothing that was not.
fn runtime_note(release: bool, measured: &BTreeMap<Variant, Measured>) -> String {
    if !release {
        return "Latency and memory are not measured: this is a debug build, and D8 measures the release build."
            .to_owned();
    }
    let without = |has: fn(&Runtime) -> bool| -> Vec<&str> {
        measured
            .iter()
            .filter(|(_, m)| !has(&m.runtime))
            .map(|(v, _)| v.name())
            .collect()
    };
    let runs = measured
        .values()
        .find_map(|m| m.runtime.latency.map(|[small, _]| small.runs));
    let no_latency = without(|r| r.latency.is_some());
    let no_memory = without(|r| r.peak_memory_bytes.is_some());
    let has_memory = no_memory.len() < measured.len();
    let mut note = match (runs, has_memory) {
        (Some(_), true) => format!(
            "Latency and memory were measured in this run ({}).",
            this_cpu()
        ),
        (Some(_), false) => format!("Latency was measured in this run ({}).", this_cpu()),
        (None, true) => format!("Peak memory was measured in this run ({}).", this_cpu()),
        (None, false) => return "Latency and memory are not measured.".to_owned(),
    };
    if let Some(runs) = runs {
        note.push_str(&format!(
            " Latency: classify and rank with 20 candidates, inputs of {} and {} bytes, {runs} sequential runs each \
             after {WARMUP_RUNS} warm-up runs that are not counted.",
            SIZES[0], SIZES[1]
        ));
    }
    if has_memory {
        note.push_str(&format!(
            " Peak memory: a fresh child process, {RUNS} runs of the larger input."
        ));
    }
    for (what, names) in [("Latency", no_latency), ("Peak memory", no_memory)] {
        if !names.is_empty() {
            note.push_str(&format!(
                " {what} is not measured for {}.",
                names.join(", ")
            ));
        }
    }
    let repeated: Vec<&str> = measured
        .iter()
        .filter(|(_, m)| m.runtime.latency_repeated)
        .map(|(v, _)| v.name())
        .collect();
    if !repeated.is_empty() {
        note.push_str(&format!(
            " The latency run of {} was repeated once after a missed limit (D8).",
            repeated.join(", ")
        ));
    }
    note
}
