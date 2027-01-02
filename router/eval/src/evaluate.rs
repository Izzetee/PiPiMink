//! Correct categories and quality lost (D17, D18). Detection, decision and evidence are those of `core`.

use pipimink_router_core::classify::{Category, Classifier, Detected, detect_category};
use pipimink_router_core::request::{InputBuilder, Role};
use pipimink_router_core::score::{Decision, Level, decide, rank};
use pipimink_router_core::snapshot::{Profile, Snapshot, Timestamp};

use crate::prompts::Prompt;

/// The labels of D18, in the order of the report.
pub const LABELS: [Category; 8] = [
    Category::Coding,
    Category::CodingSecurity,
    Category::Reasoning,
    Category::Summarization,
    Category::InstructionFollowing,
    Category::CreativeWriting,
    Category::FactualQa,
    Category::General,
];
pub const LANGS: [&str; 2] = ["de", "en"];

/// The time at which every decision and value is taken: two weeks after the benchmarks of `models.json`.
const TEST_TIME: &str = "2026-12-15T00:00:00Z";
const NANO: f64 = 1e9;

#[allow(clippy::expect_used, reason = "a constant that the tests parse")]
pub fn fixed_test_time() -> Timestamp {
    Timestamp::parse(TEST_TIME).expect("the test time is valid")
}

pub struct Outcome {
    pub id: String,
    pub category: Category,
    /// Index into `LANGS`.
    pub lang: usize,
    pub detected: String,
    pub correct: bool,
    /// Quality lost in billionths; `None` when no allowed model has evidence and the prompt is left out.
    pub lost_nano: Option<u64>,
}

pub struct Evaluation {
    pub outcomes: Vec<Outcome>,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Tally {
    pub correct: u32,
    pub total: u32,
}

impl Tally {
    fn add(&mut self, correct: bool) {
        self.correct += u32::from(correct);
        self.total += 1;
    }
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Shares {
    pub overall: Tally,
    /// In the order of `LABELS`.
    pub categories: [Tally; 8],
    /// In the order of `LANGS`.
    pub languages: [Tally; 2],
}

/// Sums are whole numbers, so that two variants compare without rounding.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Quality {
    pub lost_nano: u64,
    pub counted: u32,
    pub left_out: u32,
    /// Nearest rank: the smallest loss that at least 95 % of the counted prompts do not exceed.
    pub p95_nano: u64,
}

impl Quality {
    /// For display only; rounded.
    pub fn mean_nano(&self) -> Option<u64> {
        let counted = u64::from(self.counted);
        (self.lost_nano + counted / 2).checked_div(counted)
    }
}

impl Evaluation {
    pub fn shares(&self) -> Shares {
        let mut shares = Shares::default();
        for outcome in &self.outcomes {
            shares.overall.add(outcome.correct);
            for (tally, label) in shares.categories.iter_mut().zip(LABELS) {
                if label == outcome.category {
                    tally.add(outcome.correct);
                }
            }
            for (lang, tally) in shares.languages.iter_mut().enumerate() {
                if lang == outcome.lang {
                    tally.add(outcome.correct);
                }
            }
        }
        shares
    }

    pub fn quality(&self) -> Quality {
        let mut lost: Vec<u64> = self.outcomes.iter().filter_map(|o| o.lost_nano).collect();
        lost.sort_unstable();
        let rank = (95 * lost.len()).div_ceil(100);
        let counted = u32::try_from(lost.len()).unwrap_or(u32::MAX);
        Quality {
            lost_nano: lost.iter().sum(),
            counted,
            left_out: u32::try_from(self.outcomes.len() - lost.len()).unwrap_or(u32::MAX),
            p95_nano: rank
                .checked_sub(1)
                .and_then(|i| lost.get(i))
                .copied()
                .unwrap_or_default(),
        }
    }
}

/// Every prompt as the one user message of a request, decided for the default profile of the snapshot.
pub fn evaluate(
    snapshot: &Snapshot,
    prompts: &[Prompt],
    classifier: &dyn Classifier,
) -> Result<Evaluation, String> {
    let document = snapshot.document();
    let profile = document
        .profiles
        .get(&document.default_profile)
        .ok_or("models.json: no default profile")?;
    let now = fixed_test_time();
    let outcomes = prompts
        .iter()
        .map(|prompt| {
            let mut input = InputBuilder::new();
            input.push(Role::User, [&prompt.text]);
            let detected = detect_category(input.finish().as_str(), snapshot, classifier);
            let chosen = match decide(detected, profile, snapshot, now) {
                Decision::Scored { model, .. } | Decision::NoEvidence { model, .. } => Some(model),
                Decision::NoSafeDefault => None,
            };
            Outcome {
                id: prompt.id.clone(),
                category: prompt.category,
                lang: prompt.lang,
                detected: detected.as_str().to_owned(),
                correct: detected.as_str() == prompt.category.as_str(),
                lost_nano: lost(prompt.category, chosen, profile, snapshot, now),
            }
        })
        .collect();
    Ok(Evaluation { outcomes })
}

/// `max(0, reference(c) - value(chosen, c))` of D18 for the true category `c`. No answer has the value 0.
fn lost(
    category: Category,
    chosen: Option<&str>,
    profile: &Profile,
    snapshot: &Snapshot,
    now: Timestamp,
) -> Option<u64> {
    // The evidence of the scorer: `score` is `value(m, c)`, 0 at level none.
    let candidates = rank(Detected::Classified(category), profile, snapshot, now);
    let level = candidates.iter().map(|c| c.level).max()?;
    if level == Level::None {
        return None;
    }
    let reference = candidates
        .iter()
        .filter(|c| c.level == level)
        .map(|c| c.score)
        .fold(0.0, f64::max);
    let value = candidates
        .iter()
        .find(|c| Some(c.model) == chosen)
        .map_or(0.0, |c| c.score);
    // Both are between 0 and 1.
    Some(((reference - value).max(0.0) * NANO).round() as u64)
}

/// Per prompt, +1 when only the variant is correct, -1 when only keywords are. `None` unless both answered the same
/// prompts in the same order.
pub fn difference(variant: &Evaluation, keywords: &Evaluation) -> Option<Vec<i8>> {
    let ids = |e: &Evaluation| e.outcomes.iter().map(|o| o.id.clone()).collect::<Vec<_>>();
    (ids(variant) == ids(keywords)).then(|| {
        variant
            .outcomes
            .iter()
            .zip(&keywords.outcomes)
            .map(|(v, k)| i8::from(v.correct) - i8::from(k.correct))
            .collect()
    })
}
