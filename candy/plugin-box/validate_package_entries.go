package box

// validate_package_entries.go — D-CANDY-2: a `package:` entry holds a package NAME, never a
// version. The rule is mechanical and narrow on purpose: it refuses a version OPERATOR, which is
// the spelling every manager gives a pin (`name=1.2`, `name>=1.2`, `name~1.2`) and which no
// package name contains. It does NOT try to refuse a bare rpm `name-VERSION`, because that form
// is indistinguishable from a legitimate name: measured over this org's 226 manifests, the
// `^name-<digits>` pattern has twelve matches and every one is a Debian package (`libx11-6`,
// `libpango-1.0-0`, `libkrb5-3`, …), so a rule built on it would refuse valid packages in both
// ubuntu candies. A pin authored as `name-VERSION` stays a review finding; the mechanical
// control covers the form that is unambiguous (`charly=2026.268.1917`, the one entry the whole
// org carried before opencharly/charly#1364).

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
