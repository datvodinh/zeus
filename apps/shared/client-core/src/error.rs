/// Error from [`Core::ingest`].
#[derive(Debug)]
pub struct BadEvent(pub String);

impl std::fmt::Display for BadEvent {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "bad event: {}", self.0)
    }
}
impl std::error::Error for BadEvent {}

#[cfg(test)]
mod tests {
    use super::BadEvent;

    #[test]
    fn a_bad_event_says_what_was_wrong_with_it() {
        let e = BadEvent("expected value at line 1 column 1".to_owned());
        assert_eq!(
            e.to_string(),
            "bad event: expected value at line 1 column 1"
        );
        let as_error: &dyn std::error::Error = &e;
        assert!(as_error.source().is_none());
    }
}
