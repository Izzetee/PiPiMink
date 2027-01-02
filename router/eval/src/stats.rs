//! The paired bootstrap of D18: the same input gives the same result on every run and machine.

use crate::evaluate::Evaluation;

const SEED: u64 = 0x0D18;
const SAMPLES: usize = 10_000;
/// The two ends are taken by nearest rank from the sorted sample sums, without interpolation: the 250th and the
/// 9750th of 10000 (2.5 % and 97.5 %).
const LOW_RANK: usize = 250;
const HIGH_RANK: usize = 9750;

/// The 95 % interval of a difference of correct counts among `n` prompts.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Interval {
    pub low: i64,
    pub high: i64,
    pub n: u32,
}

/// SplitMix64.
struct Generator(u64);

impl Generator {
    fn next(&mut self) -> u64 {
        self.0 = self.0.wrapping_add(0x9E37_79B9_7F4A_7C15);
        let mut z = self.0;
        z = (z ^ (z >> 30)).wrapping_mul(0xBF58_476D_1CE4_E5B9);
        z = (z ^ (z >> 27)).wrapping_mul(0x94D0_49BB_1331_11EB);
        z ^ (z >> 31)
    }

    /// Uniform below `n`, which is not 0 (Lemire's method with rejection).
    fn below(&mut self, n: u64) -> u64 {
        let threshold = n.wrapping_neg() % n;
        loop {
            let product = u128::from(self.next()) * u128::from(n);
            if product as u64 >= threshold {
                return (product >> 64) as u64;
            }
        }
    }
}

/// The difference of a variant to keywords over the prompts both answered. Only `new` makes one.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Paired {
    difference: i64,
    interval: Interval,
}

impl Paired {
    /// `None` without a prompt, or unless both answered the same prompts in the same order.
    pub fn new(variant: &Evaluation, keywords: &Evaluation) -> Option<Self> {
        let ids = |e: &Evaluation| e.outcomes.iter().map(|o| o.id.clone()).collect::<Vec<_>>();
        if ids(variant) != ids(keywords) {
            return None;
        }
        // Per prompt, +1 when only the variant is correct, -1 when only keywords are.
        let differences: Vec<i8> = variant
            .outcomes
            .iter()
            .zip(&keywords.outcomes)
            .map(|(v, k)| i8::from(v.correct) - i8::from(k.correct))
            .collect();
        Some(Self {
            difference: differences.iter().map(|d| i64::from(*d)).sum(),
            interval: interval(&differences)?,
        })
    }

    pub fn n(&self) -> u32 {
        self.interval.n
    }

    /// Correct prompts of the variant minus those of keywords.
    pub fn difference(&self) -> i64 {
        self.difference
    }

    pub fn interval(&self) -> Interval {
        self.interval
    }
}

/// `None` without a prompt.
pub fn interval(differences: &[i8]) -> Option<Interval> {
    let n = u32::try_from(differences.len()).ok().filter(|n| *n > 0)?;
    let mut generator = Generator(SEED);
    let mut sums: Vec<i64> = (0..SAMPLES)
        .map(|_| {
            (0..n)
                .filter_map(|_| differences.get(generator.below(u64::from(n)) as usize))
                .map(|d| i64::from(*d))
                .sum()
        })
        .collect();
    sums.sort_unstable();
    Some(Interval {
        low: *sums.get(LOW_RANK - 1)?,
        high: *sums.get(HIGH_RANK - 1)?,
        n,
    })
}
