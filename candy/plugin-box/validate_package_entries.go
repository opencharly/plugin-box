package box

// validate_package_entries.go — D-CANDY-2: a `package:` entry holds a package NAME, never a
// version. The rule refuses a version OPERATOR (`=`, `>`, `<`, `~`), which is how every manager
// spells a constraint and which no package name contains.
//
// It deliberately does NOT refuse a bare rpm `name-VERSION`. That form is indistinguishable from
// a legitimate name — `libx11-6`, `libpango-1.0-0` and `libkrb5-3` are Debian packages, not pins —
// so a rule built on the pattern would refuse valid entries. A constraint written that way is a
// review finding; the mechanical control covers the form that is unambiguous.

import "strings"

// packageVersionOperators are the characters a version CONSTRAINT can carry that a package name
// never does. `-`, `_`, `+` and `.` are legal in names and are deliberately absent.
const packageVersionOperators = "=<>~"

// validatePackageEntries reports every authored package entry that carries a version operator.
func validatePackageEntries(vc *vctx, e *vErr) {
	for _, name := range sortedKeys(vc.models) {
		m := vc.models[name]
		check := func(section string, entries []string) {
			for _, p := range entries {
				body := stripManagerLocator(p)
				if i := strings.IndexAny(body, packageVersionOperators); i >= 0 {
					e.Add("candy %q: %s entry %q carries a version operator %q — a package: entry holds a package NAME, not a version (D-CANDY-2: the manager installs the newest the repository serves)", name, section, p, string(body[i]))
				}
			}
		}
		check("package", m.TopPackages)
		for _, s := range m.TagSections {
			check("package", s.Package)
			for mgr, ms := range s.Managers {
				check("package ("+mgr+")", ms.Packages)
			}
		}
	}
}

// stripManagerLocator drops a leading `manager:` from an entry, so `pacman:foo=1.2` is judged on
// `foo=1.2`. spec's #ManagerLocator is the escape hatch that names a manager explicitly; the
// manager prefix is not part of the name.
func stripManagerLocator(p string) string {
	if i := strings.Index(p, ":"); i > 0 {
		return p[i+1:]
	}
	return p
}
