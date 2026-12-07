package reflectionless

import (
	"bytes"
	"fmt"
	"io"
	"text/template"
)

const generatedCodeTemplates = `{{define "fallbackMethods"}}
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

{{define "unmarshalMethodStart"}}// {{.UnmarshalMethod}} unmarshals an attribute value into the receiver.
func ({{.ReceiverName}} {{.ReceiverType}}) {{.UnmarshalMethod}}(in {{.TypesQualifier}}.AttributeValue) error {
	if {{.ReceiverName}} == nil {
		return {{.ErrorQualifier}}.Errorf("unmarshal failed: nil receiver")
	}
	if in == nil {
		var zero {{.ValueType}}
		*{{.ReceiverName}} = zero
		return nil
	}
	if _, isNull := in.(*{{.TypesQualifier}}.AttributeValueMemberNULL); isNull {
		var zero {{.ValueType}}
		*{{.ReceiverName}} = zero
		return nil
	}
	root, ok := in.(*{{.TypesQualifier}}.AttributeValueMemberM)
	if !ok {
		return {{.ErrorQualifier}}.Errorf("unmarshal failed: expected map attribute value")
	}
	attrs := root.Value
{{end}}

{{define "embeddedPointerAllocations"}}{{if .NilGuards}}
	if _, ok := attrs[{{printf "%q" .DynamoName}}]; ok {
		{{range .NilGuards}}if {{$.ReceiverName}}.{{.Selector}} == nil {
			{{$.ReceiverName}}.{{.Selector}} = new({{.TypeName}})
		}
		{{end}}
	}
{{end}}{{end}}

{{define "unmarshalNullField"}}
	if raw, ok := attrs[{{printf "%q" .DynamoName}}]; ok {
		_, isNull := raw.(*{{.TypesQualifier}}.AttributeValueMemberNULL)
		if raw == nil || isNull {
			var zero {{.FieldType}}
			{{.ReceiverName}}.{{.Selector}} = zero
		} else {
{{end}}

{{define "unmarshalCollectionField"}}{{template "unmarshalNullField" .}}
			decoded, err := {{.DecodeExpr}}
			{{.ReceiverName}}.{{.Selector}} = {{.AssignExpr}}
			if err != nil {
				return err
			}
		}
	}
{{end}}

{{define "unmarshalScalarField"}}{{template "unmarshalNullField" .}}
			{{if .NumberToString}}var value string
			switch mv := raw.(type) {
			case *{{.TypesQualifier}}.AttributeValueMemberS:
				value = mv.Value
			case *{{.TypesQualifier}}.AttributeValueMemberN:
				value = mv.Value
			default:
				return {{.ErrorQualifier}}.Errorf({{printf "%q" (printf "unmarshal failed: unexpected attribute value type for field %s" .DynamoName) }})
			}
			{{.ReceiverName}}.{{.Selector}} = {{.ValueExpr}}
			{{else}}mv, ok := raw.(*{{.TypesQualifier}}.AttributeValueMember{{.MemberSuffix}})
			if !ok {
				return {{.ErrorQualifier}}.Errorf({{printf "%q" (printf "unmarshal failed: unexpected attribute value type for field %s" .DynamoName) }})
			}
{{if .NumericCheck}}{{.NumericCheck}}{{else}}			{{.ReceiverName}}.{{.Selector}} = {{.ValueExpr}}{{end}}{{end}}
		}
	}
{{end}}

{{define "unmarshalFallbackField"}}{{template "unmarshalNullField" .}}
			var out {{.BaseType}}
			if err := {{.AttributeValueQualifier}}.Unmarshal(raw, &out); err != nil {
				return err
			}
			{{.ReceiverName}}.{{.Selector}} = {{.AssignExpr}}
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

{{define "marshalFallbackField"}}
		if av, err := {{.AttributeValueQualifier}}.Marshal({{.ValueExpr}}); err != nil {
			return nil, err
		} else if av != nil {
			out[{{printf "%q" .DynamoName}}] = av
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
	FieldCount              int
	DynamoName              string
	FieldType               string
	Selector                string
	BaseType                string
	MemberSuffix            string
	DecodeExpr              string
	AssignExpr              string
	ValueExpr               string
	EncodedExpr             string
	NumericCheck            string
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

func renderSource(source []byte, opts Options, packageName string, structs []Struct) ([]byte, error) {
	if opts.TemplatePath == "" {
		return source, nil
	}
	tmpl, err := template.ParseFiles(opts.TemplatePath)
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	data := struct {
		Source  string
		Package string
		Target  string
		Structs []Struct
	}{string(source), packageName, opts.Target, structs}
	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, data); err != nil {
		return nil, fmt.Errorf("execute template: %w", err)
	}
	return rendered.Bytes(), nil
}
