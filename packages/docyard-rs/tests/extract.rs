use std::path::PathBuf;

fn fixture(name: &str) -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("tests/fixtures")
        .join(name)
}

#[test]
fn extracts_an_openapi_spec() {
    let files = docyard::extract(fixture("docyard.toml")).expect("extraction succeeds");
    assert_eq!(files.len(), 1);
    let file = &files[0];
    assert_eq!(file.docyard, docyard::SCHEMA_VERSION);
    assert_eq!(file.language, "openapi");
    assert_eq!(file.name, "petstore");
    assert_eq!(file.version, "1.0.0");
    assert!(!file.items.is_empty());
    assert!(file.items.iter().all(|item| !item.id.is_empty()));
}

#[test]
fn json_output_round_trips_through_the_types() {
    let raw = docyard::extract_json(fixture("docyard.toml")).unwrap();
    let parsed: Vec<docyard::File> = serde_json::from_str(&raw).unwrap();
    let reparsed: Vec<docyard::File> =
        serde_json::from_str(&serde_json::to_string(&parsed).unwrap()).unwrap();
    assert_eq!(parsed, reparsed);
}

#[test]
fn reports_extractor_errors() {
    let err = docyard::extract(fixture("broken.toml")).unwrap_err();
    assert!(
        matches!(err, docyard::Error::Extraction(ref msg) if msg.contains("missing.yaml")),
        "{err}"
    );
}

#[test]
fn reports_a_missing_config_file() {
    let err = docyard::extract(fixture("no-such.toml")).unwrap_err();
    assert!(matches!(err, docyard::Error::Extraction(_)), "{err}");
}

#[test]
fn rejects_paths_with_nul_bytes() {
    let err = docyard::extract("bad\0path").unwrap_err();
    assert!(matches!(err, docyard::Error::InvalidPath));
}
