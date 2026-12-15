// Command license-audit comprueba que ninguna dependencia del proyecto
// usa una licencia copyleft y genera el aviso de licencias de terceros.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type module struct {
	Path     string
	Version  string
	Dir      string
	Main     bool
	Indirect bool
}

// allowed contiene las licencias compatibles con la distribución comercial
// de SpaPDF: son permisivas y no obligan a publicar el código fuente.
var allowed = map[string]bool{
	"MIT":          true,
	"BSD-2-Clause": true,
	"BSD-3-Clause": true,
	"Apache-2.0":   true,
	"ISC":          true,
	"CC0-1.0":      true,
	"0BSD":         true,
	"Unlicense":    true,
	"MPL-2.0":      true,
}

func main() {
	mods, err := listModules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "no se pudo listar los módulos: %v\n", err)
		os.Exit(1)
	}

	report := &bytes.Buffer{}
	fmt.Fprintln(report, "SpaPDF — Aviso de licencias de terceros")
	fmt.Fprintln(report, "==========================================")
	fmt.Fprintln(report)
	fmt.Fprintln(report, "Este archivo enumera las dependencias que se enlazan en SpaPDF y su licencia.")
	fmt.Fprintln(report, "Las licencias permisivas no obligan a publicar el código fuente de SpaPDF,")
	fmt.Fprintln(report, "pero sí exigen conservar los avisos que se incluyen a continuación.")
	fmt.Fprintln(report)

	type entry struct {
		mod     module
		license string
		text    string
	}

	var entries []entry
	failures := 0

	for _, mod := range mods {
		if mod.Main {
			// El propio proyecto se audita aparte.
			continue
		}
		license, text := detectLicense(mod)
		if !allowed[license] {
			failures++
			fmt.Fprintf(os.Stderr, "LICENCIA NO PERMITIDA: %s %s -> %s\n", mod.Path, mod.Version, license)
		}
		entries = append(entries, entry{mod: mod, license: license, text: text})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].mod.Path < entries[j].mod.Path
	})

	for _, e := range entries {
		kind := "directa"
		if e.mod.Indirect {
			kind = "indirecta"
		}
		fmt.Fprintf(report, "%s %s (%s, dependencia %s)\n", e.mod.Path, e.mod.Version, e.license, kind)
	}

	report.WriteString("\n\n===== Textos de las licencias =====\n")
	for _, e := range entries {
		fmt.Fprintf(report, "\n----- %s %s (%s) -----\n", e.mod.Path, e.mod.Version, e.license)
		if e.text != "" {
			report.WriteString(strings.TrimRight(e.text, "\n"))
			report.WriteString("\n")
		}
	}

	outPath := filepath.Join("build", "licenses", "THIRD_PARTY_NOTICES.txt")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "no se pudo crear el directorio de salida: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(outPath, report.Bytes(), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "no se pudo escribir %s: %v\n", outPath, err)
		os.Exit(1)
	}

	fmt.Printf("licencias verificadas: %d módulos, %d no permitidas\n", len(entries), failures)
	fmt.Printf("aviso generado en %s\n", outPath)

	if failures > 0 {
		os.Exit(1)
	}
}

// listModules devuelve los módulos que realmente se enlazan en los binarios
// de SpaPDF (dependencias de compilación, no solo de pruebas).
func listModules() ([]module, error) {
	template := "{{if .Module}}{{.Module.Path}}\t{{.Module.Version}}\t{{.Module.Dir}}\t{{if .Module.Main}}main{{else}}dep{{end}}{{end}}"
	cmd := exec.Command("go", "list", "-deps", "-f", template, "./...")

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	// go list -m -json aporta la información de si cada módulo es una
	// dependencia directa del go.mod.
	direct := map[string]bool{}
	metaCmd := exec.Command("go", "list", "-m", "-json", "all")
	var metaOut bytes.Buffer
	metaCmd.Stdout = &metaOut
	if err := metaCmd.Run(); err == nil {
		decoder := json.NewDecoder(&metaOut)
		for {
			var meta struct {
				Path     string
				Indirect bool
			}
			if err := decoder.Decode(&meta); err != nil {
				break
			}
			direct[meta.Path] = !meta.Indirect
		}
	}

	seen := map[string]bool{}
	var mods []module
	for _, line := range strings.Split(stdout.String(), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) < 3 || fields[0] == "" {
			continue
		}
		if seen[fields[0]] {
			continue
		}
		seen[fields[0]] = true
		mods = append(mods, module{
			Path:     fields[0],
			Version:  fields[1],
			Dir:      fields[2],
			Main:     len(fields) > 3 && fields[3] == "main",
			Indirect: !direct[fields[0]],
		})
	}
	return mods, nil
}

// detectLicense identifica la licencia de un módulo leyendo sus archivos
// LICENSE y devuelve también el texto para el aviso.
func detectLicense(mod module) (string, string) {
	if mod.Dir == "" {
		return "SIN-DATOS", ""
	}

	entries, err := os.ReadDir(mod.Dir)
	if err != nil {
		return "SIN-DATOS", ""
	}

	for _, entry := range entries {
		name := strings.ToUpper(entry.Name())
		if !strings.HasPrefix(name, "LICENSE") && !strings.HasPrefix(name, "COPYING") {
			continue
		}
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(mod.Dir, entry.Name()))
		if err != nil {
			continue
		}
		text := string(data)
		return classify(text), text
	}
	return "SIN-LICENCIA", ""
}

// classify reconoce las licencias más habituales por su texto.
func classify(text string) string {
	lower := strings.ToLower(text)

	switch {
	case strings.Contains(lower, "gnu affero general public license"):
		return "AGPL-3.0"
	case strings.Contains(lower, "gnu lesser general public license"):
		return "LGPL"
	case strings.Contains(lower, "gnu general public license"):
		return "GPL"
	case strings.Contains(lower, "mozilla public license"):
		return "MPL-2.0"
	case strings.Contains(lower, "apache license") && strings.Contains(lower, "version 2.0"):
		return "Apache-2.0"
	case strings.Contains(lower, "permission is hereby granted, free of charge"):
		return "MIT"
	case strings.Contains(lower, "redistribution and use in source and binary forms"):
		if strings.Contains(lower, "neither the name of") {
			return "BSD-3-Clause"
		}
		return "BSD-2-Clause"
	case strings.Contains(lower, "permission to use, copy, modify, and/or distribute"):
		return "ISC"
	case strings.Contains(lower, "this is free and unencumbered software released into the public domain"):
		return "Unlicense"
	case strings.Contains(lower, "creative commons legal code"):
		return "CC0-1.0"
	}
	return "DESCONOCIDA"
}
