//! Decision logic of the PiPiMink router: no async, no network, no file access, no clock.

pub mod classify;
pub mod request;
pub mod score;
pub mod snapshot;
