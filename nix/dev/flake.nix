{
  description = "Inputs only Docyard's development needs";

  # Kept apart so projects using the Docyard module do not lock them. Nothing
  # here may be named like an input of the root flake: it would replace that
  # input in the development outputs. Their nixpkgs is only for their own
  # evaluation; the tools come from the root flake's.
  inputs = {
    hooks-nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    git-hooks = {
      url = "github:cachix/git-hooks.nix";
      inputs.nixpkgs.follows = "hooks-nixpkgs";
    };
    treefmt = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "hooks-nixpkgs";
    };
  };

  outputs = _: {};
}
