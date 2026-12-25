package rewrite

// Holder is where a value sits, as Visitor.Marked tells it: the marks of
// the name that holds it, or that holds the list that it is an element
// of (Own), and those of all the names of that name's group (Group). It
// has no marks where no name holds the value, or a list inside a list
// does.
type Holder struct {
	Own, Group uint8
	List       bool // the value is an element of a list
}

// element returns the holder of the elements of a list that sits at h.
func (h Holder) element() Holder {
	if h.List {
		return Holder{List: true}
	}
	h.List = true
	return h
}

// groupMarks is what the names of one array or object say of it: the
// marks of all of them, and whether it is a list, whose names are all
// integers.
type groupMarks struct {
	marks uint8
	list  bool
}

// add adds a name of the group. An integer has no mark.
func (g *groupMarks) add(name []byte, mark func([]byte) uint8) {
	if intKey(name) {
		return
	}
	g.list = false
	g.marks |= mark(name)
}

// under returns the holder of the value of name in the group g, which
// sits at h.
func (g groupMarks) under(h Holder, name []byte, mark func([]byte) uint8) Holder {
	if g.list {
		return h.element()
	}
	if g.marks == 0 || intKey(name) {
		return Holder{Group: g.marks}
	}
	return Holder{Own: mark(name), Group: g.marks}
}

// itemsMarks returns the groupMarks of items, the elements of a
// serialized array or object.
func itemsMarks(items []item, mark func([]byte) uint8) groupMarks {
	g := groupMarks{list: true}
	for _, it := range items {
		g.add(it.name, mark)
	}
	return g
}

// jsonMarks holds the marks of a scan of a JSON text. The names of an
// object after a string say too what the string is, so the first pass of
// RewriteJSONWith keeps the groupMarks of each object, two bytes each, in
// the order in which the objects start, and the second pass reads them in
// that order.
type jsonMarks struct {
	mark   func(name []byte) uint8 // nil for none
	marked func(h Holder)
	groups []groupMarks
	next   int    // the second pass: the index of the next object
	at     Holder // where the value being read sits
}

// open starts an object and returns its index in groups.
func (m *jsonMarks) open(walk bool) int {
	if m.mark == nil {
		return 0
	}
	if !walk {
		m.groups = append(m.groups, groupMarks{list: true})
		return len(m.groups) - 1
	}
	m.next++
	return m.next - 1
}

// name reads a name of the object of index i, which sits at h: the first
// pass adds it to the marks of the object, and the second one sets where
// its value sits.
func (m *jsonMarks) name(walk bool, i int, h Holder, name []byte) {
	switch {
	case m.mark == nil:
	case walk:
		m.at = m.groups[i].under(h, name, m.mark)
	default:
		m.groups[i].add(name, m.mark)
	}
}

// second returns the marks for the second pass over the same text, a
// value that sits at h.
func (m *jsonMarks) second(marked func(h Holder), h Holder) jsonMarks {
	return jsonMarks{mark: m.mark, marked: marked, groups: m.groups, at: h}
}
