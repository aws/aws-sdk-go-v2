package reflectionless

import (
	"fmt"
	"io"
	"text/template"
)

const generatedCodeTemplates = `{{define "unmarshalTypeError"}}
		var value string
		switch in.(type) {
		case *{{.TypesQualifier}}.AttributeValueMemberB:
			value = "binary"
		case *{{.TypesQualifier}}.AttributeValueMemberBOOL:
			value = "bool"
		case *{{.TypesQualifier}}.AttributeValueMemberBS:
			value = "binary set"
		case *{{.TypesQualifier}}.AttributeValueMemberL:
			value = "list"
		case *{{.TypesQualifier}}.AttributeValueMemberN:
			value = "number"
		case *{{.TypesQualifier}}.AttributeValueMemberNS:
			value = "number set"
		case *{{.TypesQualifier}}.AttributeValueMemberS:
			value = "string"
		case *{{.TypesQualifier}}.AttributeValueMemberSS:
			value = "string set"
		default:
			return {{.ErrorQualifier}}.Errorf("unsupported AttributeValue type, %T", in)
		}
		return &{{.AttributeValueQualifier}}.UnmarshalTypeError{Value: value, Type: reflect.TypeOf((*{{.ValueType}})(nil)).Elem()}{{end}}

{{define "unmarshalPrologue"}}
	if {{.ReceiverName}} == nil {
		return {{.ErrorQualifier}}.Errorf("unmarshal failed: nil receiver")
	}
	if _, isNull := in.(*{{.TypesQualifier}}.AttributeValueMemberNULL); in == nil || isNull {
		var zero {{.ValueType}}
		*{{.ReceiverName}} = zero
		return nil
	}{{end}}

{{define "convertMethods"}}
// {{.UnmarshalMethod}} unmarshals an attribute value into the receiver.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.UnmarshalMethod}}(in {{.TypesQualifier}}.AttributeValue) error {
	type {{.FallbackAlias}} {{.FallbackType}}
	return {{.AttributeValueQualifier}}.Unmarshal(in, (*{{.FallbackAlias}})({{.ReceiverName}}))
}

// {{.MarshalMethod}} marshals the receiver into an attribute value.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.MarshalMethod}}() ({{.TypesQualifier}}.AttributeValue, error) {
	type {{.FallbackAlias}} {{.FallbackType}}
	return {{.AttributeValueQualifier}}.Marshal((*{{.FallbackAlias}})({{.ReceiverName}}))
}
{{end}}

{{define "shadowMethods"}}
// {{.UnmarshalMethod}} unmarshals an attribute value into the receiver.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.UnmarshalMethod}}(in {{.TypesQualifier}}.AttributeValue) error {
{{- template "unmarshalPrologue" .}}
	if _, ok := in.(*{{.TypesQualifier}}.AttributeValueMemberM); !ok {
{{- template "unmarshalTypeError" .}}
	}
	type {{.ShadowAlias}} = {{.ValueType}}
	return {{.AttributeValueQualifier}}.Unmarshal(in, &struct {
		*{{.ShadowAlias}}
		{{.MarshalMethod}}   struct{} ` + "`dynamodbav:\"-\"`" + `
		{{.UnmarshalMethod}} struct{} ` + "`dynamodbav:\"-\"`" + `
	}{ {{- .ShadowAlias}}: {{.ReceiverName}}})
}

// {{.MarshalMethod}} marshals the receiver into an attribute value.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.MarshalMethod}}() ({{.TypesQualifier}}.AttributeValue, error) {
	if {{.ReceiverName}} == nil {
		return &{{.TypesQualifier}}.AttributeValueMemberNULL{Value: true}, nil
	}
	type {{.ShadowAlias}} = {{.ValueType}}
	return {{.AttributeValueQualifier}}.Marshal(&struct {
		*{{.ShadowAlias}}
		{{.MarshalMethod}}   struct{} ` + "`dynamodbav:\"-\"`" + `
		{{.UnmarshalMethod}} struct{} ` + "`dynamodbav:\"-\"`" + `
	}{ {{- .ShadowAlias}}: {{.ReceiverName}}})
}
{{end}}

{{define "unmarshalMethodStart"}}// {{.UnmarshalMethod}} unmarshals an attribute value into the receiver.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.UnmarshalMethod}}(in {{.TypesQualifier}}.AttributeValue) error {
{{- template "unmarshalPrologue" .}}
	root, ok := in.(*{{.TypesQualifier}}.AttributeValueMemberM)
	if !ok {
{{- template "unmarshalTypeError" .}}
	}
	attrs := root.Value
{{- if .FieldNames}}
	for k := range root.Value {
		switch k {
		case {{range $i, $name := .FieldNames}}{{if $i}}, {{end}}{{printf "%q" $name}}{{end}}:
			continue
		}
		attrs = make(map[string]{{.TypesQualifier}}.AttributeValue, len(root.Value))
		for k, v := range root.Value {
			switch {
			case {{range $i, $name := .FieldNames}}{{if $i}}, {{end}}k == {{printf "%q" $name}}{{end}}:
				attrs[k] = v
{{- range .FieldNames}}
			case strings.EqualFold(k, {{printf "%q" .}}):
				if _, exact := root.Value[{{printf "%q" .}}]; !exact {
					attrs[{{printf "%q" .}}] = v
				}
{{- end}}
			}
		}
		break
	}
{{- end}}
{{end}}

{{define "embeddedPointerAllocations"}}{{if .NilGuards}}
	if _, ok := attrs[{{printf "%q" .DynamoName}}]; ok {
		{{range .NilGuards}}if {{$.ReceiverName}}.{{.Selector}} == nil {
			{{$.ReceiverName}}.{{.Selector}} = new({{.TypeName}})
		}
		{{end}}
	}
{{end}}{{end}}

{{define "unmarshalWrapped"}}
			wrapped := struct {
				V {{.FieldType}} {{.WrapperTag}}
			}{V: {{.ReceiverName}}.{{.Selector}}}
			err := {{.AttributeValueQualifier}}.Unmarshal(&{{.TypesQualifier}}.AttributeValueMemberM{Value: map[string]{{.TypesQualifier}}.AttributeValue{"v": raw}}, &wrapped)
			{{.ReceiverName}}.{{.Selector}} = wrapped.V
			if err != nil {
				return err
			}
{{- end}}

{{define "unmarshalWrappedField"}}
	if raw, ok := attrs[{{printf "%q" .DynamoName}}]; ok {
{{- template "unmarshalWrapped" .}}
	}
{{end}}

{{define "unmarshalNullCase"}}
		case nil, *{{.TypesQualifier}}.AttributeValueMemberNULL:
			var zero {{.FieldType}}
			{{.ReceiverName}}.{{.Selector}} = zero
			decoded = true
{{- end}}

{{define "unmarshalScalarField"}}
	if raw, ok := attrs[{{printf "%q" .DynamoName}}]; ok {
		decoded := false
		switch mv := raw.(type) {
{{- template "unmarshalNullCase" .}}
		case *{{.TypesQualifier}}.AttributeValueMember{{.MemberSuffix}}:
			{{.FastDecode}}
{{- if .NumberToString}}
		case *{{.TypesQualifier}}.AttributeValueMemberN:
			{{.FastDecode}}
{{- end}}
		}
		if !decoded {
{{- template "unmarshalWrapped" .}}
		}
	}
{{end}}

{{define "unmarshalCollectionField"}}
	if raw, ok := attrs[{{printf "%q" .DynamoName}}]; ok {
		decoded := false
		switch raw.(type) {
{{- template "unmarshalNullCase" .}}
		default:
			if value, ok := {{.DecodeExpr}}; ok {
				{{.ReceiverName}}.{{.Selector}} = {{.AssignExpr}}
				decoded = true
			}
		}
		if !decoded {
{{- template "unmarshalWrapped" .}}
		}
	}
{{end}}

{{define "unmarshalMethodEnd"}}
	return nil
}
{{end}}

{{define "marshalMethodStart"}}// {{.MarshalMethod}} marshals the receiver into an attribute value.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.MarshalMethod}}() ({{.TypesQualifier}}.AttributeValue, error) {
	if {{.ReceiverName}} == nil {
		return &{{.TypesQualifier}}.AttributeValueMemberNULL{Value: true}, nil
	}
	out := make(map[string]{{.TypesQualifier}}.AttributeValue, {{.FieldCount}})
{{end}}

{{define "marshalConditionsStart"}}{{if .GuardCondition}}
	if {{.GuardCondition}} {
{{end}}{{if .OmitCondition}}
	if {{.OmitCondition}} {
{{end}}{{end}}
{{define "marshalConditionsEnd"}}{{if .OmitCondition}}
	}
{{end}}{{if .GuardCondition}}
	}
{{end}}{{end}}

{{define "marshalWrappedField"}}
	{
		wrapped := struct {
			V {{.FieldType}} {{.WrapperTag}}
		}{V: {{.ReceiverName}}.{{.Selector}}}
		av, err := {{.AttributeValueQualifier}}.Marshal(&wrapped)
		if err != nil {
			return nil, err
		}
		if wrappedM, ok := av.(*{{.TypesQualifier}}.AttributeValueMemberM); ok {
			if v, ok := wrappedM.Value["v"]; ok {
				out[{{printf "%q" .DynamoName}}] = v
			}
		}
	}
{{end}}

{{define "marshalEncodedField"}}
		out[{{printf "%q" .DynamoName}}] = {{.EncodedExpr}}
{{end}}

{{define "marshalMethodEnd"}}
	return &{{.TypesQualifier}}.AttributeValueMemberM{Value: out}, nil
}
{{end}}`

var generatedCodeTemplate = template.Must(template.New("generated-code").Parse(generatedCodeTemplates))

type generatedTemplateWriter struct {
	dst    io.Writer
	name   string
	err    error
	target generationTarget
}

func (w *generatedTemplateWriter) Execute(name string, data generatedTemplateData) {
	if w.err != nil {
		return
	}
	w.name = name
	data.applyTarget(w.target)
	w.err = executeGeneratedTemplate(w.dst, name, data)
}

func (w *generatedTemplateWriter) Err() error {
	if w.err == nil {
		return nil
	}
	return fmt.Errorf("render generated %s template: %w", w.name, w.err)
}

type generatedTemplateData struct {
	TypesQualifier          string
	AttributeValueQualifier string
	MarshalMethod           string
	UnmarshalMethod         string
	ReceiverName            string
	ReceiverType            string
	ValueType               string
	ErrorQualifier          string
	FallbackType            string
	FallbackAlias           string
	ShadowAlias             string
	FieldCount              int
	FieldNames              []string
	DynamoName              string
	FieldType               string
	WrapperTag              string
	Selector                string
	MemberSuffix            string
	FastDecode              string
	DecodeExpr              string
	AssignExpr              string
	EncodedExpr             string
	NumberToString          bool
	GuardCondition          string
	OmitCondition           string
	NilGuards               []EmbeddedPointerGuard
}

func (d *generatedTemplateData) applyTarget(target generationTarget) {
	d.TypesQualifier = target.typesQualifier
	d.AttributeValueQualifier = target.attributeValueQualifier
	d.MarshalMethod = target.marshalMethod
	d.UnmarshalMethod = target.unmarshalMethod
}

func executeGeneratedTemplate(dst io.Writer, name string, data generatedTemplateData) error {
	return generatedCodeTemplate.ExecuteTemplate(dst, name, data)
}
