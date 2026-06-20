package config

import (
	"errors"
	"fmt"
	"reflect"
)

type Config struct {
	Location string
	models   map[string]any
}

func NewConfig(location string) *Config {
	return &Config{
		Location: location,
		models:   map[string]any{},
	}
}

func (c *Config) AddModel(name string, T any) {
	c.models[name] = T
}

func (c *Config) GetModel(name string) (any, error) {
	model, ok := c.models[name]
	if !ok {
		return nil, errors.New("model not found")
	}
	return model, nil
}

func (c *Config) GetDestination(name string) (any, error) {
	model, err := c.GetModel(name)
	if err != nil {
		return nil, fmt.Errorf("model not mapped: %w", err)
	}

	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}

	return reflect.New(modelType).Interface(), nil
}
