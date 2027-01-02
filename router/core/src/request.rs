//! The decision input of a request (design D4 point 4 of router-decision-api).

use std::fmt;

/// The longest decision input in bytes.
pub const MAX_INPUT_BYTES: usize = 16384;

/// Who wrote a message, as far as the decision input cares.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Role {
    System,
    User,
    Other,
}

/// The text that is classified. It is prompt text: its `Debug` output shows the length only.
#[derive(PartialEq, Eq)]
pub struct DecisionInput(String);

impl DecisionInput {
    pub fn as_str(&self) -> &str {
        &self.0
    }
}

impl fmt::Debug for DecisionInput {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "DecisionInput({} bytes)", self.0.len())
    }
}

/// Parts joined with `\n` and cut to `MAX_INPUT_BYTES` on a character boundary.
#[derive(Default)]
struct Joined {
    text: String,
    has_part: bool,
    /// Something was cut off, so nothing may follow.
    cut: bool,
}

impl Joined {
    fn push(&mut self, part: &str) {
        if self.cut {
            return;
        }
        if self.has_part {
            if self.text.len() == MAX_INPUT_BYTES {
                self.cut = true;
                return;
            }
            self.text.push('\n');
        }
        self.has_part = true;
        let room = MAX_INPUT_BYTES - self.text.len();
        let end = part.floor_char_boundary(room);
        self.cut = end < part.len();
        self.text.push_str(part.get(..end).unwrap_or_default());
    }
}

/// Collects the decision input from the messages of a request: the texts of all `system` messages in order, then the
/// text of the last `user` message. It holds at most `MAX_INPUT_BYTES` for each of the two, whatever the request's size.
#[derive(Default)]
pub struct InputBuilder {
    system: Joined,
    user: Joined,
}

impl InputBuilder {
    pub fn new() -> Self {
        Self::default()
    }

    /// Takes the next message of the request with the texts of its text parts; a string content is one part.
    pub fn push<I>(&mut self, role: Role, parts: I)
    where
        I: IntoIterator,
        I::Item: AsRef<str>,
    {
        let joined = match role {
            Role::System => &mut self.system,
            Role::User => {
                self.user = Joined::default();
                &mut self.user
            }
            Role::Other => return,
        };
        for part in parts {
            joined.push(part.as_ref());
        }
    }

    pub fn finish(self) -> DecisionInput {
        let mut input = self.system;
        if self.user.has_part {
            input.push(&self.user.text);
        }
        DecisionInput(input.text)
    }
}
