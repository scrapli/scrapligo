package netconf

import (
	"reflect"
	"testing"
)

func TestOptionsAreApplied(t *testing.T) { //nolint: funlen
	cases := []struct {
		name       string
		newOptions func(...Option) any
		option     Option
	}{
		{
			name:       "cancel-commit/persist-id",
			newOptions: func(o ...Option) any { return newCancelCommitOptions(o...) },
			option:     WithPersistID("foo"),
		},
		{
			name:       "close/force",
			newOptions: func(o ...Option) any { return newCloseOptions(o...) },
			option:     WithForceClose(),
		},
		{
			name:       "copy-config/source-type",
			newOptions: func(o ...Option) any { return newCopyConfigOptions(o...) },
			option:     WithSourceType(DatastoreTypeCandidate),
		},
		{
			name:       "copy-config/target-type",
			newOptions: func(o ...Option) any { return newCopyConfigOptions(o...) },
			option:     WithTargetType(DatastoreTypeCandidate),
		},
		{
			name:       "delete-config/target-type",
			newOptions: func(o ...Option) any { return newDeleteConfigOptions(o...) },
			option:     WithTargetType(DatastoreTypeCandidate),
		},
		{
			name:       "edit-config/datastore",
			newOptions: func(o ...Option) any { return newEditConfigOptions(o...) },
			option:     WithDatastore(DatastoreTypeCandidate),
		},
		{
			name:       "edit-config/target-type",
			newOptions: func(o ...Option) any { return newEditConfigOptions(o...) },
			option:     WithTargetType(DatastoreTypeCandidate),
		},
		{
			name:       "edit-config/default-operation",
			newOptions: func(o ...Option) any { return newEditConfigOptions(o...) },
			option:     WithDefaultOperation(DefaultOperationReplace),
		},
		{
			name:       "edit-config/test-option",
			newOptions: func(o ...Option) any { return newEditConfigOptions(o...) },
			option:     WithTestOption(TestOptionSet),
		},
		{
			name:       "edit-config/error-option",
			newOptions: func(o ...Option) any { return newEditConfigOptions(o...) },
			option:     WithErrorOption(ErrorOptionContinueOnError),
		},
		{
			name:       "edit-data/datastore",
			newOptions: func(o ...Option) any { return newEditDataOptions(o...) },
			option:     WithDatastore(DatastoreTypeCandidate),
		},
		{
			name:       "edit-data/default-operation",
			newOptions: func(o ...Option) any { return newEditDataOptions(o...) },
			option:     WithDefaultOperation(DefaultOperationReplace),
		},
		{
			name:       "get/filter",
			newOptions: func(o ...Option) any { return newGetOptions(o...) },
			option:     WithFilter("<foo/>"),
		},
		{
			name:       "get/filter-type",
			newOptions: func(o ...Option) any { return newGetOptions(o...) },
			option:     WithFilterType(FilterTypeXpath),
		},
		{
			name:       "get/filter-namespace-prefix",
			newOptions: func(o ...Option) any { return newGetOptions(o...) },
			option:     WithFilterNamespacePrefix("foo"),
		},
		{
			name:       "get/filter-namespace",
			newOptions: func(o ...Option) any { return newGetOptions(o...) },
			option:     WithFilterNamespace("urn:foo"),
		},
		{
			name:       "get/defaults-type",
			newOptions: func(o ...Option) any { return newGetOptions(o...) },
			option:     WithDefaultsType(DefaultsTypeTrim),
		},
		{
			name:       "get-config/source-type",
			newOptions: func(o ...Option) any { return newGetConfigOptions(o...) },
			option:     WithSourceType(DatastoreTypeCandidate),
		},
		{
			name:       "get-config/filter",
			newOptions: func(o ...Option) any { return newGetConfigOptions(o...) },
			option:     WithFilter("<foo/>"),
		},
		{
			name:       "get-config/filter-type",
			newOptions: func(o ...Option) any { return newGetConfigOptions(o...) },
			option:     WithFilterType(FilterTypeXpath),
		},
		{
			name:       "get-config/filter-namespace-prefix",
			newOptions: func(o ...Option) any { return newGetConfigOptions(o...) },
			option:     WithFilterNamespacePrefix("foo"),
		},
		{
			name:       "get-config/filter-namespace",
			newOptions: func(o ...Option) any { return newGetConfigOptions(o...) },
			option:     WithFilterNamespace("urn:foo"),
		},
		{
			name:       "get-config/defaults-type",
			newOptions: func(o ...Option) any { return newGetConfigOptions(o...) },
			option:     WithDefaultsType(DefaultsTypeTrim),
		},
		{
			name:       "get-data/datastore",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithDatastore(DatastoreTypeCandidate),
		},
		{
			name:       "get-data/filter",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithFilter("<foo/>"),
		},
		{
			name:       "get-data/filter-type",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithFilterType(FilterTypeXpath),
		},
		{
			name:       "get-data/filter-namespace-prefix",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithFilterNamespacePrefix("foo"),
		},
		{
			name:       "get-data/filter-namespace",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithFilterNamespace("urn:foo"),
		},
		{
			name:       "get-data/config-filter",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithConfigFilter(ConfigFilterFalse),
		},
		{
			name:       "get-data/max-depth",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithMaxDepth(5),
		},
		{
			name:       "get-data/origin-filters",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithOriginFilters("<origin-filter>or:intended</origin-filter>"),
		},
		{
			name:       "get-data/origin",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithOrigin(),
		},
		{
			name:       "get-data/defaults-type",
			newOptions: func(o ...Option) any { return newGetDataOptions(o...) },
			option:     WithDefaultsType(DefaultsTypeTrim),
		},
		{
			name:       "get-schema/format",
			newOptions: func(o ...Option) any { return newGetSchemaOptions(o...) },
			option:     WithSchemaFormat(SchemaFormatYin),
		},
		{
			name:       "get-schema/version",
			newOptions: func(o ...Option) any { return newGetSchemaOptions(o...) },
			option:     WithVersion("2024-01-01"),
		},
		{
			name:       "lock/datastore",
			newOptions: func(o ...Option) any { return newLockOptions(o...) },
			option:     WithDatastore(DatastoreTypeCandidate),
		},
		{
			name:       "lock/target-type",
			newOptions: func(o ...Option) any { return newLockOptions(o...) },
			option:     WithTargetType(DatastoreTypeCandidate),
		},
		{
			name:       "raw-rpc/base-namespace-prefix",
			newOptions: func(o ...Option) any { return newRawRPCOptions(o...) },
			option:     WithNetconfBaseNamespacePrefix("foo"),
		},
		{
			name:       "raw-rpc/extra-namespaces",
			newOptions: func(o ...Option) any { return newRawRPCOptions(o...) },
			option:     WithExtraNamespaces([][2]string{{"foo", "urn:foo"}}),
		},
		{
			name:       "unlock/datastore",
			newOptions: func(o ...Option) any { return newUnlockOptions(o...) },
			option:     WithDatastore(DatastoreTypeCandidate),
		},
		{
			name:       "unlock/target-type",
			newOptions: func(o ...Option) any { return newUnlockOptions(o...) },
			option:     WithTargetType(DatastoreTypeCandidate),
		},
		{
			name:       "validate/source",
			newOptions: func(o ...Option) any { return newValidateOptions(o...) },
			option:     WithSource(DatastoreTypeCandidate),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if reflect.DeepEqual(c.newOptions(), c.newOptions(c.option)) {
				t.Fatalf("%s: option had no effect on the operation options", c.name)
			}
		})
	}
}
