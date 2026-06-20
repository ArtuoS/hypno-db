package insert

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/ArtuoS/hypno-db/internal/config"
	"github.com/ArtuoS/hypno-db/internal/tools/pather"
)

type Insert struct {
	config *config.Config
}

func NewCommand(config *config.Config) *Insert {
	return &Insert{
		config: config,
	}
}

func (i *Insert) Execute(ctx context.Context, input InsertModel) error {
	var (
		tableLocation string
		pageLocation  string
	)

	tableLocation = i.buildTableLocation(input.Table)
	if err := pather.TableExists(tableLocation); err != nil {
		return err
	}

	pk, err := input.Key()
	if err != nil {
		return fmt.Errorf("error getting input key: %w", err)
	}

	destination, err := i.config.GetDestination(input.Table)
	if err != nil {
		return err
	}

	pageLocation = i.buildPageLocation(input.Table, pk.Value)
	if err := pather.GetPage(pageLocation, destination); err != nil {
		if !errors.Is(err, pather.ErrPageNotFound) {
			return fmt.Errorf("error getting page: %w", err)
		}
	}

	if err := mapPropertiesToDestination(input, destination); err != nil {
		return err
	}

	return pather.SavePage(pageLocation, destination)
}

func (i *Insert) buildTableLocation(table string) string {
	return fmt.Sprintf(i.config.Location+"/%s", table)
}

func (i *Insert) buildPageLocation(table, id string) string {
	return fmt.Sprintf(i.config.Location+"/%s/%s", table, id)
}

func mapPropertiesToDestination(input InsertModel, destination any) error {
	val := reflect.ValueOf(destination)

	if val.Kind() != reflect.Pointer || val.IsNil() {
		return errors.New("destination must be a non-nil pointer")
	}

	elem := val.Elem()
	if elem.Kind() != reflect.Struct {
		return errors.New("destination must point to a struct")
	}

	for _, v := range input.Properties {
		field := elem.FieldByName(v.Name)

		if !field.IsValid() {
			return fmt.Errorf("property %q does not exist in destination", v.Name)
		}

		if !field.CanSet() {
			return fmt.Errorf("property %q is not settable (unexported field?)", v.Name)
		}

		fieldValue := reflect.ValueOf(v.Value)
		if !fieldValue.Type().AssignableTo(field.Type()) {
			return fmt.Errorf("property %q: cannot assign %s to field of type %s",
				v.Name, fieldValue.Type(), field.Type())
		}

		field.Set(fieldValue)
	}

	return nil
}
