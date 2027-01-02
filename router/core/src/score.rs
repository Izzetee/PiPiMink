//! Candidates, evidence, rank and reason (design D6 of router-decision-api). Time is an argument; nothing here reads a
//! clock. No cost term.

use crate::classify::{Category, Detected};
use crate::snapshot::{Model, Profile, Snapshot, Timestamp};

/// A category is measured from this many distinct tasks.
const MIN_RESULTS: u64 = 2;
const MAX_AGE_SECONDS: i64 = 180 * 24 * 60 * 60;
const AGE_FACTOR: f64 = 0.9;
/// One point of the judge's scale: no wider interval makes two models equal.
const EQUAL_CAP: f64 = 0.10;
const EQUAL_TOLERANCE: f64 = 1e-9;

/// How good the evidence for a model in a category is. A higher level always ranks first.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub enum Level {
    None,
    Overall,
    Category,
}

impl Level {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::None => "none",
            Self::Overall => "overall",
            Self::Category => "category",
        }
    }
}

/// A model of the profile that is available, with its evidence for one category.
#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Candidate<'a> {
    pub model: &'a str,
    pub level: Level,
    /// `B` and `h` of D6, both 0 at level `None`.
    pub score: f64,
    pub margin: f64,
    /// Rounded to whole milliseconds.
    pub latency_ms: Option<u32>,
    /// The sum that was measured. Every candidate of a level has the same number of parts, so sums compare like
    /// means, and without rounding.
    latency_sum: Option<u64>,
    tags: Tags,
}

/// `T` of D6, in the order of its value.
#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
enum Tags {
    Weakness,
    Neither,
    Strength,
}

#[derive(Debug, PartialEq)]
pub enum Decision<'a> {
    /// The first of the rank.
    Scored { model: &'a str, reason: String },
    /// No candidate has evidence: the profile's default model.
    NoEvidence { model: &'a str, reason: String },
    /// A default answer is due and the default model is not available.
    NoSafeDefault,
}

/// Every candidate of the profile, best first. The order of the profile's list plays no part.
pub fn rank<'a>(
    category: Detected<'_>,
    profile: &'a Profile,
    snapshot: &Snapshot,
    now: Timestamp,
) -> Vec<Candidate<'a>> {
    let mut left = candidates(category, profile, snapshot, now);
    let mut ranked = Vec::with_capacity(left.len());
    while let Some(round) = Round::of(&left) {
        left.retain(|c| c.model != round.winner.model);
        ranked.push(round.winner);
    }
    ranked
}

/// The decision for a category: rank 1 and what set it apart from rank 2.
pub fn decide<'a>(
    category: Detected<'_>,
    profile: &'a Profile,
    snapshot: &Snapshot,
    now: Timestamp,
) -> Decision<'a> {
    let mut left = candidates(category, profile, snapshot, now);
    let count = left.len();
    let Some(first) = Round::of(&left).filter(|r| r.winner.level != Level::None) else {
        let default = profile.default_model.as_str();
        return if snapshot.document().models.contains_key(default) {
            Decision::NoEvidence {
                model: default,
                reason: "default=no_evidence".to_owned(),
            }
        } else {
            Decision::NoSafeDefault
        };
    };
    let winner = first.winner;
    left.retain(|c| c.model != winner.model);
    let decided = Round::of(&left).map_or("only", |second| first.against(&second.winner));
    let latency = winner
        .latency_ms
        .map_or_else(|| "none".to_owned(), |ms| ms.to_string());
    Decision::Scored {
        model: winner.model,
        reason: format!(
            "category={} evidence={} candidates={count} score={:.2} margin={:.2} ms={latency} decided={decided}",
            category.as_str(),
            winner.level.as_str(),
            winner.score,
            winner.margin,
        ),
    }
}

/// The models of the profile that the snapshot lists as available.
fn candidates<'a>(
    category: Detected<'_>,
    profile: &'a Profile,
    snapshot: &Snapshot,
    now: Timestamp,
) -> Vec<Candidate<'a>> {
    let document = snapshot.document();
    let active: Vec<&str> = document.categories.keys().map(String::as_str).collect();
    let terms = tag_terms(category);
    profile
        .models
        .iter()
        .filter_map(|name| {
            let model = document.models.get(name)?;
            let evidence = evidence(model, category.as_str(), &active, now);
            Some(Candidate {
                model: name,
                level: evidence.level,
                score: evidence.score,
                margin: evidence.margin,
                latency_ms: evidence.latency_sum.and_then(|sum| {
                    // The mean of `u32` values, rounded, is a `u32`.
                    u32::try_from((sum + evidence.parts / 2) / evidence.parts).ok()
                }),
                latency_sum: evidence.latency_sum,
                tags: tags(model, terms),
            })
        })
        .collect()
}

struct Evidence {
    level: Level,
    score: f64,
    margin: f64,
    latency_sum: Option<u64>,
    /// The number of values in `latency_sum`, at least 1.
    parts: u64,
}

fn evidence(model: &Model, category: &str, active: &[&str], now: Timestamp) -> Evidence {
    let measured = |category: &str| {
        model
            .benchmark(category)
            .filter(|r| r.results >= MIN_RESULTS)
    };
    let factor = |last_run_at: Timestamp| {
        // A time in the future gives a negative age, so it counts as `now`.
        if now.unix_seconds() - last_run_at.unix_seconds() > MAX_AGE_SECONDS {
            AGE_FACTOR
        } else {
            1.0
        }
    };
    if let Some(result) = measured(category) {
        let factor = factor(result.last_run_at);
        return Evidence {
            level: Level::Category,
            score: result.score * factor,
            margin: result.margin * factor,
            latency_sum: result.latency_ms.map(u64::from),
            parts: 1,
        };
    }
    let (mut count, mut score, mut squares, mut latency) = (0, 0.0, 0.0, Some(0));
    for result in active.iter().filter_map(|c| measured(c)) {
        let factor = factor(result.last_run_at);
        count += 1;
        score += result.score * factor;
        squares += (result.margin * factor).powi(2);
        latency = latency
            .zip(result.latency_ms)
            .map(|(sum, ms)| sum + u64::from(ms));
    }
    let n = active.len();
    // More than half of the active categories.
    if 2 * count <= n {
        return Evidence {
            level: Level::None,
            score: 0.0,
            margin: 0.0,
            latency_sum: None,
            parts: 1,
        };
    }
    Evidence {
        level: Level::Overall,
        score: score / n as f64,
        margin: squares.sqrt() / n as f64,
        latency_sum: latency.filter(|_| count == n),
        parts: n as u64,
    }
}

fn tag_terms(category: Detected<'_>) -> &'static [&'static str] {
    let Detected::Classified(category) = category else {
        return &[];
    };
    match category {
        Category::Coding => &["code", "coding", "programming", "debug", "software"],
        Category::CodingSecurity => &["security", "secure", "vulnerab"],
        Category::Reasoning => &["reason", "logic", "math", "analytic"],
        Category::Summarization => &["summar", "condens"],
        Category::InstructionFollowing => &["instruction", "format", "structured"],
        Category::CreativeWriting => &["creative", "story", "poetry", "fiction", "narrative"],
        Category::FactualQa => &["fact", "knowledge", "trivia", "question-answer"],
        Category::General => &[],
    }
}

fn tags(model: &Model, terms: &[&str]) -> Tags {
    if terms.iter().any(|t| model.strength_contains(t)) {
        Tags::Strength
    } else if terms.iter().any(|t| model.weakness_contains(t)) {
        Tags::Weakness
    } else {
        Tags::Neither
    }
}

/// `x` is better than `m` by more than the interval of the two.
fn clearly_better(x: &Candidate<'_>, m: &Candidate<'_>) -> bool {
    let interval = (x.margin * x.margin + m.margin * m.margin).sqrt();
    x.score - m.score > interval.min(EQUAL_CAP) + EQUAL_TOLERANCE
}

/// One round of the rank of D6: what is left after each step, and the winner.
struct Round<'a> {
    winner: Candidate<'a>,
    equal: Vec<Candidate<'a>>,
    fast: Vec<Candidate<'a>>,
    close: Vec<Candidate<'a>>,
    tagged: Vec<Candidate<'a>>,
}

impl<'a> Round<'a> {
    /// `None` when no candidate is left.
    fn of(left: &[Candidate<'a>]) -> Option<Self> {
        let level = left.iter().map(|c| c.level).max()?;
        let of_level = || left.iter().filter(|c| c.level == level);
        // The highest score, then the smaller margin, then the first name.
        let best = of_level().max_by(|a, b| {
            a.score
                .total_cmp(&b.score)
                .then(b.margin.total_cmp(&a.margin))
                .then(b.model.cmp(a.model))
        })?;
        let equal: Vec<_> = of_level()
            .filter(|m| !clearly_better(best, m))
            .copied()
            .collect();
        let fast: Vec<_> = match equal.iter().filter_map(|c| c.latency_sum).min() {
            // Up to 1.2 times the lowest, in whole numbers.
            Some(lowest) => equal
                .iter()
                .filter(|c| c.latency_sum.is_some_and(|l| 5 * l <= 6 * lowest))
                .copied()
                .collect(),
            None => equal.clone(),
        };
        let close: Vec<_> = fast
            .iter()
            .filter(|m| !fast.iter().any(|x| clearly_better(x, m)))
            .copied()
            .collect();
        let highest = close.iter().map(|c| c.tags).max()?;
        let tagged: Vec<_> = close
            .iter()
            .filter(|c| c.tags == highest)
            .copied()
            .collect();
        let winner = *tagged.iter().min_by_key(|c| c.model)?;
        Some(Self {
            winner,
            equal,
            fast,
            close,
            tagged,
        })
    }

    /// What decided this round against the runner-up, the `decided` of the reason.
    fn against(&self, runner_up: &Candidate<'_>) -> &'static str {
        let holds = |set: &[Candidate<'_>]| set.iter().any(|c| c.model == runner_up.model);
        if runner_up.level < self.winner.level {
            "evidence"
        } else if !holds(&self.equal) {
            "benchmark"
        } else if !holds(&self.fast) {
            "latency"
        } else if !holds(&self.close) {
            "benchmark"
        } else if !holds(&self.tagged) {
            "tags"
        } else {
            "name"
        }
    }
}
