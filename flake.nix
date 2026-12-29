{
	inputs = {
		nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
		edil.url = "github:Quierounnombre/go-Edil";
		edil.inputs.nixpkgs.follows = "nixpkgs";
	};

	outputs = { self, nixpkgs, edil }:
	let
		system = "x86_64-linux";
		pkgs = nixpkgs.legacyPackages.${system};
		edilBin = edil.packages.${system}.default;
		mdEdil = self.packages.${system}.default;
		# Runs a script on a writable copy of the repo. No deps yet, so no vendor dir.
		goCheck = name: script: pkgs.runCommand name { nativeBuildInputs = [ pkgs.go ]; } ''
			cp -r ${./.} src
			chmod -R u+w src
			cd src
			export HOME=$TMPDIR GOTOOLCHAIN=local
			${script}
			touch $out
		'';
	in {
		packages.${system}.default = pkgs.buildGoModule {
			pname = "md-edil";
			version = "0.1.0";
			src = ./.;
			subPackages = [ "cmd/md-edil" ];
			vendorHash = null;
		};

		devShells.${system}.default = pkgs.mkShell {
			packages = [ pkgs.go edilBin ];
		};

		checks.${system} = {
			test = goCheck "test" "go test ./...";
			lint = goCheck "lint" "go vet -vettool=${edilBin}/bin/edil ./...";
			md = pkgs.runCommand "md" {} ''
				${mdEdil}/bin/md-edil ${./.}
				touch $out
			'';
		};
	};
}
