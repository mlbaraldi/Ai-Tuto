package config

import (
	"os"

	"tuto/internal/types"
)

func (c *Config) applyFile(fc fileConfig) error {
	if fc.Repo != "" {
		c.Repo = fc.Repo
	}
	if fc.Model != "" {
		c.Model = fc.Model
	}
	if fc.Language != "" {
		c.Language = fc.Language
	}
	if fc.BaseURL != "" {
		c.BaseURL = fc.BaseURL
	}
	if fc.PollInterval > 0 {
		c.PollInterval = fc.PollInterval
	}
	if fc.Debounce > 0 {
		c.Debounce = fc.Debounce
	}
	if len(fc.TipTypes) > 0 {
		parsed, err := parseTipTypes(fc.TipTypes)
		if err != nil {
			return err
		}
		c.TipTypes = parsed
	}
	if fc.TutoFile != "" {
		c.TutoFile = fc.TutoFile
	}
	if fc.Readme != nil {
		c.Readme = *fc.Readme
	}
	c.APIKey = fc.APIKey
	return nil
}

func (c *Config) applyEnv() error {
	if v := os.Getenv("TUTO_API_KEY"); v != "" {
		c.APIKey = v
	}
	if v := os.Getenv("TUTO_MODEL"); v != "" {
		c.Model = v
	}
	if v := os.Getenv("TUTO_BASE_URL"); v != "" {
		c.BaseURL = v
	}
	if v := os.Getenv("TUTO_LANGUAGE"); v != "" {
		c.Language = v
	}
	if v := os.Getenv("TUTO_TUTO_FILE"); v != "" {
		c.TutoFile = v
	}
	if v := os.Getenv("TUTO_README"); v != "" {
		c.Readme = v == "1" || v == "true"
	}
	return nil
}

func (c *Config) applyOverrides(ov Overrides) error {
	if ov.Repo != nil && *ov.Repo != "" {
		c.Repo = *ov.Repo
	}
	if ov.Model != nil && *ov.Model != "" {
		c.Model = *ov.Model
	}
	if ov.Language != nil && *ov.Language != "" {
		c.Language = *ov.Language
	}
	if ov.BaseURL != nil && *ov.BaseURL != "" {
		c.BaseURL = *ov.BaseURL
	}
	if ov.Poll != nil && *ov.Poll > 0 {
		c.PollInterval = *ov.Poll
	}
	if ov.Debounce != nil && *ov.Debounce > 0 {
		c.Debounce = *ov.Debounce
	}
	if ov.TipTypes != nil {
		if *ov.TipTypes == "" {
			c.TipTypes = append([]types.TipCategory(nil), allTipTypes...)
			return nil
		}
		names := splitCSV(*ov.TipTypes)
		parsed, err := parseTipTypes(names)
		if err != nil {
			return err
		}
		c.TipTypes = parsed
	}
	if ov.TutoFile != nil {
		c.TutoFile = *ov.TutoFile
	}
	if ov.Readme != nil {
		c.Readme = *ov.Readme
	}
	return nil
}

func parseTipTypes(names []string) ([]types.TipCategory, error) {
	out := make([]types.TipCategory, 0, len(names))
	for _, name := range names {
		c := types.TipCategory(name)
		if !c.IsValid() {
			return nil, ErrUnknownTipType{Category: name}
		}
		out = append(out, c)
	}
	return out, nil
}
