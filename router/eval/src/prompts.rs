//! The prompt files of D18. An error names the line, never anything read from it.

use std::collections::BTreeSet;

use pipimink_router_core::classify::Category;
use serde::Deserialize;

use crate::evaluate::{LABELS, LANGS};

pub struct Prompt {
    pub id: String,
    /// Index into `LANGS`.
    pub lang: usize,
    pub category: Category,
    pub text: String,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Line {
    id: String,
    lang: String,
    category: String,
    text: String,
}

/// An id is printed, so it must be exactly `<lang>-<category>-<nn>` and cannot hold any other text.
pub fn parse_prompts(content: &str) -> Result<Vec<Prompt>, String> {
    let mut seen = BTreeSet::new();
    let mut prompts = Vec::new();
    for (number, line) in content.lines().enumerate() {
        let prompt = parse(line)
            .filter(|p| seen.insert(p.id.clone()))
            .ok_or_else(|| format!("prompt file, line {}: not a valid prompt", number + 1))?;
        prompts.push(prompt);
    }
    if prompts.is_empty() {
        return Err("prompt file: no prompt".to_owned());
    }
    Ok(prompts)
}

fn parse(line: &str) -> Option<Prompt> {
    // The error of `serde_json` can quote the line, so it is dropped.
    let line: Line = serde_json::from_str(line).ok()?;
    let lang = LANGS.iter().position(|l| *l == line.lang)?;
    let category = LABELS.into_iter().find(|c| c.as_str() == line.category)?;
    let number = line
        .id
        .strip_prefix(&format!("{}-{}-", line.lang, line.category))?;
    (number.len() == 2 && number.bytes().all(|b| b.is_ascii_digit())).then_some(Prompt {
        id: line.id,
        lang,
        category,
        text: line.text,
    })
}
