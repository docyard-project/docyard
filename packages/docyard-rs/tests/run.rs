// The command line runs in this process and writes to its standard streams,
// so only the exit status is checked here.

#[test]
fn a_known_command_succeeds() {
    assert_eq!(docyard::run(["schema"]), 0);
}

#[test]
fn an_unknown_command_fails() {
    assert_eq!(docyard::run(["no-such-command"]), 1);
}

#[test]
fn an_argument_with_a_nul_byte_is_refused() {
    assert_eq!(docyard::run(["bad\0argument"]), 2);
}
