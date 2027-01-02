//! The decision rule of D17: a pure function over measured values. It compares counts, never rounded shares, and a
//! value that is missing is never met.

use std::collections::BTreeMap;

use crate::evaluate::{Quality, Shares, Tally};
use crate::stats::Paired;

#[derive(Clone, Copy, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub enum Variant {
    Keywords,
    B1,
    B2,
    C1,
    C2,
}

impl Variant {
    /// The order of the report.
    pub const ALL: [Self; 5] = [Self::Keywords, Self::B1, Self::B2, Self::C1, Self::C2];
    /// The local variants in the order that wins among equals: no outside file before an outside file, one
    /// classifier before two.
    const PREFERENCE: [Self; 4] = [Self::B1, Self::C1, Self::B2, Self::C2];

    pub fn label(self) -> &'static str {
        match self {
            Self::Keywords => "(a) keywords",
            Self::B1 => "(b1) self-trained model",
            Self::B2 => "(b2) ready-made model",
            Self::C1 => "(c1) keywords and b1",
            Self::C2 => "(c2) keywords and b2",
        }
    }

    /// b2 and c2 need a file from outside.
    pub fn needs_delivery(self) -> bool {
        matches!(self, Self::B2 | Self::C2)
    }

    /// The short name in the output of `latency` and `memory`.
    pub fn name(self) -> &'static str {
        match self {
            Self::Keywords => "keywords",
            Self::B1 => "b1",
            Self::B2 => "b2",
            Self::C1 => "c1",
            Self::C2 => "c2",
        }
    }

    /// The p95 of classify and rank must stay below this (D8).
    pub fn p95_limit_us(self) -> u64 {
        match self {
            Self::Keywords => 5_000,
            _ => 30_000,
        }
    }
}

/// Peak memory of the process with its classifier (D8).
pub const MEMORY_LIMIT_BYTES: u64 = 224 << 20;

#[derive(Clone, Copy, Debug)]
pub struct Latency {
    pub p50_ns: u64,
    pub p95_ns: u64,
    pub max_ns: u64,
    /// The number of samples behind the three values.
    pub runs: usize,
}

impl Latency {
    /// D8: the p95 must be below the limit of the variant.
    pub fn within(self, variant: Variant) -> bool {
        self.p95_ns < variant.p95_limit_us() * 1000
    }
}

/// What is measured about a running variant. The last three belong to tasks 2.7 and 2.9.
#[derive(Clone, Copy, Debug, Default)]
pub struct Runtime {
    /// Inputs of 2 KiB and of 16 KiB.
    pub latency: Option<[Latency; 2]>,
    /// The first latency run missed the limit and the values are those of the second (D8).
    pub latency_repeated: bool,
    pub peak_memory_bytes: Option<u64>,
    pub file_bytes: Option<u64>,
    pub build_seconds: Option<u64>,
    pub build_peak_bytes: Option<u64>,
}

impl Runtime {
    pub fn memory_met(&self) -> Option<bool> {
        self.peak_memory_bytes
            .map(|bytes| bytes <= MEMORY_LIMIT_BYTES)
    }
}

/// One variant as measured. A variant that was not measured has no value at all.
#[derive(Clone, Debug)]
pub struct Measured {
    pub shares: Shares,
    pub quality: Option<Quality>,
    /// The difference to keywords. `paired_with` says whether it belongs to these shares.
    pub paired: Option<Paired>,
    pub runtime: Runtime,
    /// The licences of D13.
    pub licences: Option<bool>,
    /// The file rules of D17.
    pub files: Option<bool>,
    /// The delivery in M0, for b2 and c2.
    pub delivery: Option<bool>,
}

impl Measured {
    pub fn new(shares: Shares) -> Self {
        Self {
            shares,
            quality: None,
            paired: None,
            runtime: Runtime::default(),
            licences: None,
            files: None,
            delivery: None,
        }
    }

    /// The paired value, only when its number of prompts and its difference are those of the two shares.
    pub fn paired_with(&self, keywords: &Measured) -> Option<Paired> {
        let (v, k) = (self.shares.overall, keywords.shares.overall);
        self.paired.filter(|p| {
            p.n() == v.total
                && p.n() == k.total
                && p.difference() == i64::from(v.correct) - i64::from(k.correct)
        })
    }

    pub fn latency_met(&self, variant: Variant) -> Option<bool> {
        self.runtime
            .latency
            .map(|sizes| sizes.iter().all(|l| l.within(variant)))
    }

    pub fn memory_met(&self) -> Option<bool> {
        self.runtime.memory_met()
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Condition {
    Floor,
    Gain,
    Interval,
    Language,
    Quality,
    Latency,
    Memory,
    Licences,
    Files,
    Delivery,
}

impl Condition {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Floor => "floor",
            Self::Gain => "gain of 5 points",
            Self::Interval => "interval above 0",
            Self::Language => "no language over 2 points worse",
            Self::Quality => "quality lost not higher",
            Self::Latency => "latency",
            Self::Memory => "memory",
            Self::Licences => "licences",
            Self::Files => "file rules",
            Self::Delivery => "delivery in M0",
        }
    }
}

#[derive(Debug)]
pub struct Verdict {
    /// `None`: no variant may ship, M0 stops and asks the owner.
    pub choice: Option<Variant>,
    /// For each measured variant what it misses. For keywords only the floor blocks.
    pub unmet: BTreeMap<Variant, Vec<Condition>>,
}

pub fn apply(measured: &BTreeMap<Variant, Measured>) -> Verdict {
    let keywords = measured.get(&Variant::Keywords);
    let unmet: BTreeMap<_, _> = measured
        .iter()
        .map(|(variant, m)| (*variant, unmet(*variant, m, keywords)))
        .collect();
    let may_ship: Vec<(Variant, Tally)> = Variant::PREFERENCE
        .iter()
        .filter(|v| unmet.get(v).is_some_and(Vec::is_empty))
        .filter_map(|v| Some((*v, measured.get(v)?.shares.overall)))
        .collect();
    // Every variant that may ship has the number of prompts of keywords, so the counts compare.
    let best = may_ship.iter().map(|(_, t)| t.correct).max();
    let local = best.and_then(|best| {
        may_ship
            .iter()
            .find(|(_, t)| 100 * u64::from(best - t.correct) <= u64::from(t.total))
            .map(|(v, _)| *v)
    });
    let keywords_ship = unmet
        .get(&Variant::Keywords)
        .is_some_and(|u| !u.contains(&Condition::Floor));
    Verdict {
        choice: local.or_else(|| keywords_ship.then_some(Variant::Keywords)),
        unmet,
    }
}

/// `part / whole >= percent / 100` with at least one prompt.
fn at_least(tally: Tally, percent: u64) -> bool {
    tally.total > 0 && 100 * u64::from(tally.correct) >= percent * u64::from(tally.total)
}

fn floor(shares: &Shares) -> bool {
    at_least(shares.overall, 80)
        && shares
            .categories
            .iter()
            .chain(&shares.languages)
            .all(|slice| at_least(*slice, 65))
}

fn unmet(variant: Variant, m: &Measured, keywords: Option<&Measured>) -> Vec<Condition> {
    let mut unmet = Vec::new();
    let mut check = |met: bool, condition| {
        if !met {
            unmet.push(condition);
        }
    };
    check(floor(&m.shares), Condition::Floor);
    if variant != Variant::Keywords {
        // Only the same prompts compare.
        let k = keywords.filter(|k| k.shares.overall.total == m.shares.overall.total);
        let paired = k.and_then(|k| m.paired_with(k));
        check(paired.is_some_and(gain), Condition::Gain);
        check(
            paired.is_some_and(|p| p.interval().low > 0),
            Condition::Interval,
        );
        check(
            k.is_some_and(|k| no_language_worse(&m.shares, &k.shares)),
            Condition::Language,
        );
        let quality = m.quality.zip(k.and_then(|k| k.quality));
        check(
            quality.is_some_and(|(v, k)| not_higher(v, k)),
            Condition::Quality,
        );
    }
    check(m.latency_met(variant) == Some(true), Condition::Latency);
    check(m.memory_met() == Some(true), Condition::Memory);
    if variant != Variant::Keywords {
        check(m.licences == Some(true), Condition::Licences);
        check(m.files == Some(true), Condition::Files);
    }
    if variant.needs_delivery() {
        check(m.delivery == Some(true), Condition::Delivery);
    }
    unmet
}

/// At least 5 percentage points more correct categories.
fn gain(paired: Paired) -> bool {
    100 * paired.difference() >= 5 * i64::from(paired.n())
}

fn no_language_worse(variant: &Shares, keywords: &Shares) -> bool {
    variant
        .languages
        .iter()
        .zip(&keywords.languages)
        .all(|(v, k)| {
            v.total > 0
                && v.total == k.total
                && 100 * i64::from(k.correct) - 100 * i64::from(v.correct) <= 2 * i64::from(v.total)
        })
}

/// What the error of floating-point addition may put between two equal means (D18).
const MEAN_ALLOWANCE: f64 = 1e-12;

fn not_higher(variant: Quality, keywords: Quality) -> bool {
    variant
        .mean()
        .zip(keywords.mean())
        .is_some_and(|(v, k)| v - k <= MEAN_ALLOWANCE)
}
