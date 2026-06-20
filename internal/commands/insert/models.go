package insert

import "errors"

type FieldType string

const (
	Text    FieldType = "text"
	Integer FieldType = "integer"
)

type Propertie struct {
	Name      string
	Value     string
	FieldType FieldType
}

type InsertModel struct {
	Table      string
	Properties []Propertie
}

func (i *InsertModel) Key() (Propertie, error) {
	for _, v := range i.Properties {
		if v.Name == "ID" {
			return v, nil
		}
	}

	return Propertie{}, errors.New("key not found")
}
