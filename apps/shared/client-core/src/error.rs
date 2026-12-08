/// Error from [`Core::ingest`].
#[derive(Debug)]
pub struct BadEvent(pub String);

impl std::fmt::Display for BadEvent {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "bad event: {}", self.0)
    }
}
impl std::error::Error for BadEvent {}
