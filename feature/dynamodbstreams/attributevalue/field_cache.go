package attributevalue

import (
	"reflect"
	"strings"
	"sync"
)

var fieldCache = &fieldCacher{}

type fieldCacheKey struct {
	typ  reflect.Type
	opts structFieldOptions
}

type fieldCacher struct {
	cache sync.Map
}

func (c *fieldCacher) Load(key fieldCacheKey) (*cachedFields, bool) {
	if v, ok := c.cache.Load(key); ok {
		return v.(*cachedFields), true
	}
	return nil, false
}

func (c *fieldCacher) LoadOrStore(key fieldCacheKey, fs *cachedFields) (*cachedFields, bool) {
	v, ok := c.cache.LoadOrStore(key, fs)
	return v.(*cachedFields), ok
}

type cachedFields struct {
	fields       []field
	fieldsByName map[string]int
}

func (f *cachedFields) All() []field {
	return f.fields
}

func (f *cachedFields) FieldByName(name string) (field, bool) {
	fld, _, ok := f.fieldByNameMatch(name)
	return fld, ok
}

// fieldByNameMatch returns the field matching name, reporting whether the
// match was exact. An exact match is preferred; otherwise the first field
// whose name is equal to name under case folding is returned.
func (f *cachedFields) fieldByNameMatch(name string) (fld field, exact bool, ok bool) {
	pos, exact, ok := f.fieldByNameMatchPos(name)
	if !ok {
		return field{}, false, false
	}
	return f.fields[pos], exact, true
}

// fieldByNameMatchPos is fieldByNameMatch returning the field's position in
// f.fields instead of the field itself.
func (f *cachedFields) fieldByNameMatchPos(name string) (pos int, exact bool, ok bool) {
	if i, ok := f.fieldsByName[name]; ok {
		return i, true, ok
	}
	for i, fld := range f.fields {
		if strings.EqualFold(fld.Name, name) {
			return i, false, true
		}
	}
	return 0, false, false
}
