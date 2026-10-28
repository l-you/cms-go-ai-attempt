package config

import (
	"strconv"
	"time"
)

func integer(values map[string]string, key string, fallback, maximum int) (int, error) {
	text, present := values[key]
	if !present {
		return fallback, nil
	}

	value, err := strconv.Atoi(text)
	if err != nil || value <= 0 || value > maximum {
		return 0, fieldError(key)
	}

	return value, nil
}

func deadline(values map[string]string, key string, fallback time.Duration) (time.Duration, error) {
	const maximum = 30 * time.Second

	text, present := values[key]
	if !present {
		return fallback, nil
	}

	value, err := time.ParseDuration(text)
	if err != nil || value <= 0 || value > maximum {
		return 0, fieldError(key)
	}

	return value, nil
}

func parseLimits(values map[string]string) (Limits, error) {
	const (
		defaultBody       = 256 * 1024
		maximumBody       = 1024 * 1024
		defaultDepth      = 12
		maximumDepth      = 32
		defaultFields     = 20
		maximumFields     = 100
		defaultComplexity = 600
		maximumComplexity = 2000
	)

	limits := Limits{
		BodyBytes: 0, Depth: 0, Aliases: 0, RootFields: 0, Complexity: 0, VariableDepth: 0,
		ReadTimeout: 0, WriteTimeout: 0,
	}
	targets := []struct {
		key      string
		fallback int
		maximum  int
		value    *int
	}{
		{key: "CMS_GRAPHQL_BODY_BYTES", fallback: defaultBody, maximum: maximumBody, value: &limits.BodyBytes},
		{key: "CMS_GRAPHQL_DEPTH", fallback: defaultDepth, maximum: maximumDepth, value: &limits.Depth},
		{key: "CMS_GRAPHQL_ALIASES", fallback: defaultFields, maximum: maximumFields, value: &limits.Aliases},
		{key: "CMS_GRAPHQL_ROOT_FIELDS", fallback: defaultFields, maximum: maximumFields, value: &limits.RootFields},
		{key: "CMS_GRAPHQL_COMPLEXITY", fallback: defaultComplexity, maximum: maximumComplexity, value: &limits.Complexity},
		{key: "CMS_GRAPHQL_VARIABLE_DEPTH", fallback: defaultFields, maximum: maximumDepth, value: &limits.VariableDepth},
	}

	for _, target := range targets {
		value, err := integer(values, target.key, target.fallback, target.maximum)
		if err != nil {
			return Limits{}, err
		}

		*target.value = value
	}

	return limitDeadlines(values, limits)
}

func limitDeadlines(values map[string]string, limits Limits) (Limits, error) {
	const (
		defaultRead  = 10 * time.Second
		defaultWrite = 15 * time.Second
	)

	readTimeout, err := deadline(values, "CMS_READ_TIMEOUT", defaultRead)
	if err != nil {
		return Limits{}, err
	}

	writeTimeout, err := deadline(values, "CMS_WRITE_TIMEOUT", defaultWrite)
	if err != nil {
		return Limits{}, err
	}

	limits.ReadTimeout = readTimeout
	limits.WriteTimeout = writeTimeout

	return limits, nil
}

func poolConnections(values map[string]string) (int32, error) {
	const maximumPool = 20

	text, present := values["CMS_DB_MAX_CONNS"]
	if !present {
		text = "4"
	}

	value, err := strconv.ParseInt(text, 10, 32)
	if err != nil || value <= 0 || value > maximumPool {
		return 0, fieldError("CMS_DB_MAX_CONNS")
	}

	return int32(value), nil
}
