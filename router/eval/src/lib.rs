//! Evaluation of the router variants (design D17 and D18 of router-decision-api). It reads files of the repository,
//! asks Git about the worktree and opens no connection. No output holds the text of a prompt.

pub mod evaluate;
pub mod prompts;
pub mod report;
pub mod rule;
pub mod stats;

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::process::Command;

use pipimink_router_core::classify::KeywordClassifier;
use pipimink_router_core::snapshot::Snapshot;
use sha2::{Digest, Sha256};

use crate::evaluate::{Evaluation, LABELS, LANGS, evaluate};
use crate::prompts::parse_prompts;
use crate::report::{Part, SHA_LINE, decision, render, replace_file, replace_section, section};
use crate::rule::{Measured, Variant, apply};

const MODELS: &str = "router/testdata/eval/models.json";
const TUNING: &str = "router/testdata/eval/tune.jsonl";
/// The final test part. Only `report --final` opens it.
const FINAL: &str = "router/testdata/eval/prompts.jsonl";
const RESULT: &str = "router/eval/RESULT.md";
const USAGE: &str = "usage: router-eval accuracy | quality | report [--final]";

/// Runs one command in the repository that holds `directory` and returns what it prints.
pub fn run(arguments: &[String], directory: &Path) -> Result<String, String> {
    let arguments: Vec<&str> = arguments.iter().map(String::as_str).collect();
    let root = PathBuf::from(git(directory, &["rev-parse", "--show-toplevel"])?.trim_end());
    match arguments.as_slice() {
        ["accuracy"] => Ok(accuracy(&tuning(&root)?)),
        ["quality"] => Ok(quality(&tuning(&root)?)),
        ["report"] => write_report(&root, false),
        ["report", "--final"] => write_report(&root, true),
        _ => Err(USAGE.to_owned()),
    }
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

/// The keyword variant over one prompt file.
fn keywords(root: &Path, file: &str, content: Vec<u8>) -> Result<Evaluation, String> {
    let snapshot = Snapshot::from_bytes(&read(root, MODELS)?)
        .map_err(|_| format!("{MODELS} is not a valid snapshot"))?;
    let content = String::from_utf8(content).map_err(|_| format!("{file} is not UTF-8"))?;
    evaluate(&snapshot, &parse_prompts(&content)?, &KeywordClassifier)
}

fn tuning(root: &Path) -> Result<Evaluation, String> {
    keywords(root, TUNING, read(root, TUNING)?)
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
        // The report's own output does not count, so that a second run writes the same bytes.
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

fn write_report(root: &Path, last: bool) -> Result<String, String> {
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
    let evaluation = keywords(root, source, prompts)?;
    let mut measured = Measured::new(evaluation.shares());
    measured.quality = Some(evaluation.quality());
    // Later tasks add their variants, and task 2.5b the values of `runtime`.
    let measured = BTreeMap::from([(Variant::Keywords, measured)]);

    let new = replace_section(&file, &render(&part, &commit, &measured))?;
    replace_file(&root.join(RESULT), &new).map_err(|_| {
        format!("{RESULT} cannot be written; {RESULT}.new must not exist before a run")
    })?;
    Ok(match part {
        Part::Tuning => format!("{RESULT}: report on the tuning part written; no decision\n"),
        Part::Final { sha256 } => format!(
            "{RESULT}: final report written\n{SHA_LINE}{sha256}`\n{}\n",
            decision(&apply(&measured))
        ),
    })
}
