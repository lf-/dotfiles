{ lib, hplip }:
hplip.overrideAttrs (old: {
  configureFlags = old.configureFlags ++ [ "--enable-hpijs-install" ];
  # Mirrors upstream's preFixup, except that hpijs is an ELF binary rather than
  # a python script, so it must not be patched/wrapped.
  preFixup = ''
    buildPythonPath "$out ''${pythonPath[*]}"

    for bin in $out/bin/*; do
      if [[ "$(basename "$bin")" == "hpijs" ]]; then
        continue
      fi
      py=$(readlink -m $bin)
      rm $bin
      echo "patching \`$py'..."
      patchPythonScript "$py"
      echo "wrapping \`$bin'..."
      makeWrapper "$py" "$bin" \
          --prefix PATH ':' "$program_PATH" \
          --set PYTHONNOUSERSITE "true" \
          ${lib.escapeShellArgs old.makeWrapperArgs}
    done
  '';
})
