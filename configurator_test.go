package goconf_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/goconf"
)

func cleanup[T interface {
	string | []string
}](path ...T) {
	if len(path) == 0 {
		return
	}

	var mustCleanupFileIfExists func(string) = func(path string) {
		var err error

		if err = os.Remove(path); err != nil && !os.IsNotExist(err) {
			panic(fmt.Sprintf("failed to remove file at %s: %v", path, err))
		}
	}

	for _, p := range path {
		switch v := any(p).(type) {
		case string:
			mustCleanupFileIfExists(v)
		case []string:
			for _, p := range v {
				mustCleanupFileIfExists(p)
			}
		default:
			panic(fmt.Sprintf("unsupported type for cleanupFiles: %T", p))
		}
	}
}

func fileReplace(filepath string, substrOld, substrNew string) (err error) {
	var content []byte
	if content, err = os.ReadFile(filepath); err != nil {
		err = fmt.Errorf("read file: %w", err)
		return
	}

	var newContent string = strings.ReplaceAll(string(content), substrOld, substrNew)
	if err = os.WriteFile(filepath, []byte(newContent), 0600); err != nil {
		err = fmt.Errorf("write file: %w", err)
		return
	}

	return
}

// TestLoadGenericConfig will:
// 1. Try to load a config file that doesn't exist, with default behavior (reject) -> should error
// 2. Try to load a config file that doesn't exist, with create and reject behavior -> should create the file but still error
// 3. Try to load a config file that doesn't exist, with create and try behavior -> should create the file and then error because required fields are missing
// 4. Fill in the required fields, then try to load again with create and try behavior -> should load successfully
func TestLoadGenericConfig(t *testing.T) {
	type configuration struct {
		Name    string `json:"name" toml:"name" validate:"required"`
		Address struct {
			Street string `json:"street" toml:"street" validate:"required"`
			City   string `json:"city" toml:"city" validate:"required"`
		} `json:"address" toml:"address" validate:"required"`
	}

	// For each of json,toml, run the same code with a different format
	for _, format := range []string{"json", "toml"} {
		t.Run(format, func(t *testing.T) {
			var (
				filePath = fmt.Sprintf("./generic.%s", format)
				cfg      configuration
				err      error
				opt      goconf.Option
			)

			switch format {
			case "json":
				opt = goconf.WithFormat(goconf.FormatJSON)
			default:
				opt = goconf.WithFormat(goconf.FormatTOML)
			}

			// Housekeeping
			cleanup(filePath)
			defer cleanup(filePath)

			// Test starts here \\

			// 1. No file, default behavior (reject)
			cfg, err = goconf.LoadConfig[configuration](filePath, opt)
			assert.EqualError(t, err, fmt.Sprintf("config file does not exist: %s", filePath))
			assert.Empty(t, cfg)

			// 2. No file, create and reject
			cfg, err = goconf.LoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndReject), opt)
			assert.EqualError(t, err, fmt.Sprintf("config file created at %s; please fill it in and try again", filePath))
			assert.Empty(t, cfg)

			// 3. There should be a file, now should fail to load because required fields are missing
			cfg, err = goconf.LoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), opt)
			assert.Error(t, err)
			assert.Empty(t, cfg)

			// 4. Fill in the file, then should load successfully
			switch format {
			case "json":
				assert.NoError(t, fileReplace(filePath, "\"name\": \"\"", "\"name\": \"John Doe\""))
				assert.NoError(t, fileReplace(filePath, "\"street\": \"\"", "\"street\": \"123 Main St\""))
				assert.NoError(t, fileReplace(filePath, "\"city\": \"\"", "\"city\": \"Anytown\""))
			default:
				assert.NoError(t, fileReplace(filePath, "name = \"\"", "name = \"John Doe\""))
				assert.NoError(t, fileReplace(filePath, "street = \"\"", "street = \"123 Main St\""))
				assert.NoError(t, fileReplace(filePath, "city = \"\"", "city = \"Anytown\""))
			}

			cfg, err = goconf.LoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), opt)
			assert.NoError(t, err)
			assert.Equal(t, "John Doe", cfg.Name)
			assert.Equal(t, "123 Main St", cfg.Address.Street)
			assert.Equal(t, "Anytown", cfg.Address.City)
		})
	}
}

// TestMoreComplexConfig will:
// 1. Try to load a more complex config file that doesn't exist, with create and try behavior -> should create the file and then load successfully with defaults
// 2. Modify the file to have an invalid age, then try to load again with create and try behavior -> should error because age is less than 21
func TestMoreComplexConfig(t *testing.T) {
	type configuration struct {
		Name    string `json:"name" toml:"name" default:"John Doe" validate:"required"`
		Age     int    `json:"age" toml:"age" default:"30" validate:"required,gte=21"`
		Address struct {
			Street string `json:"street" toml:"street" default:"123 Main St" validate:"required"`
			City   string `toml:"city" default:"Anytown" validate:"required"`
		} `json:"address" toml:"address" validate:"required"`
		Hobbies []string `json:"hobbies" toml:"hobbies" default:"[\"reading\", \"hiking\"]"`
	}

	for _, format := range []string{"json", "toml"} {
		t.Run(format, func(t *testing.T) {
			var (
				filePath = fmt.Sprintf("./complex.%s", format)
				cfg      configuration
				err      error
				opt      goconf.Option
			)

			switch format {
			case "json":
				opt = goconf.WithFormat(goconf.FormatJSON)
			default:
				opt = goconf.WithFormat(goconf.FormatTOML)
			}

			// Housekeeping
			cleanup(filePath)
			defer cleanup(filePath)

			// Test starts here \\

			// Load config with create and try behavior, should create the file and then load successfully with defaults
			cfg, err = goconf.LoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), opt)
			assert.NoError(t, err)
			assert.Equal(t, "John Doe", cfg.Name)
			assert.Equal(t, 30, cfg.Age)
			assert.Equal(t, "123 Main St", cfg.Address.Street)
			assert.Equal(t, "Anytown", cfg.Address.City)
			assert.Equal(t, []string{"reading", "hiking"}, cfg.Hobbies)

			// Make them unable to drink in America
			switch format {
			case "json":
				assert.NoError(t, fileReplace(filePath, "\"age\": 30", "\"age\": 20"))
			default:
				assert.NoError(t, fileReplace(filePath, "age = 30", "age = 20"))
			}

			cfg, err = goconf.LoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), opt)
			assert.Error(t, err)
			assert.Empty(t, cfg)
		})
	}
}

func TestMustLoadConfig(t *testing.T) {
	type configuration struct {
		Name string `json:"name" toml:"name" validate:"required"`
	}

	for _, format := range []string{"json", "toml"} {
		t.Run(format, func(t *testing.T) {
			var (
				filePath = fmt.Sprintf("./mustload.%s", format)
				cfg      configuration
				opt      goconf.Option
			)

			switch format {
			case "json":
				opt = goconf.WithFormat(goconf.FormatJSON)
			default:
				opt = goconf.WithFormat(goconf.FormatTOML)
			}

			// Housekeeping
			cleanup(filePath)
			defer cleanup(filePath)

			// Test starts here \\

			// 1. No file, should panic
			assert.PanicsWithError(t, fmt.Sprintf("config file does not exist: %s", filePath), func() {
				goconf.MustLoadConfig[configuration](filePath, opt)
			})

			// 2. Create file but don't fill in required fields, should panic
			assert.Panics(t, func() {
				goconf.MustLoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndReject), opt)
			})

			cleanup(filePath) // Clean up the file created in step 2

			// 3. Create file and try to load, should panic because required fields are missing
			assert.Panics(t, func() {
				goconf.MustLoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), opt)
			})

			// 4. Fill in required fields, then should load successfully
			switch format {
			case "json":
				assert.NoError(t, fileReplace(filePath, "\"name\": \"\"", "\"name\": \"John Doe\""))
			default:
				assert.NoError(t, fileReplace(filePath, "name = \"\"", "name = \"John Doe\""))
			}

			assert.NotPanics(t, func() {
				cfg = goconf.MustLoadConfig[configuration](filePath, goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), opt)
			})

			assert.Equal(t, "John Doe", cfg.Name)
		})
	}
}
