package provider

import (
	"context"
	"reflect"
	"sort"
	"strings"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func toStateTags(ctx context.Context, modelTags []string, stateTags types.List) (types.List, diag.Diagnostics) {
	var dataTagsSlice []string
	diagnostics := stateTags.ElementsAs(ctx, &dataTagsSlice, false)
	if diagnostics.HasError() {
		return stateTags, diagnostics
	}

	sort.Strings(dataTagsSlice)

	modelTagsSorted := make([]string, len(modelTags))
	copy(modelTagsSorted, modelTags)
	sort.Strings(modelTagsSorted)

	if !reflect.DeepEqual(dataTagsSlice, modelTagsSorted) {
		// If item.Tags is empty, preserve null if the original state was null
		if len(modelTagsSorted) == 0 && stateTags.IsNull() {
			return types.ListNull(types.StringType), nil
		}

		tags, diagnostics := types.ListValueFrom(ctx, types.StringType, modelTagsSorted)
		if diagnostics.HasError() {
			return stateTags, diagnostics
		}
		return tags, nil
	}

	return stateTags, nil
}

// matchStateEntries returns the index of the state entry for each item entry, or -1 if the state has none.
// Labels are not unique, so all entries are matched by ID first. The remaining ones are matched by label,
// in order, and each state entry is matched at most once.
func matchStateEntries[I, S any](itemEntries []I, stateEntries []S, sameID, sameLabel func(I, S) bool) []int {
	matches := make([]int, len(itemEntries))
	for i := range matches {
		matches[i] = -1
	}

	matched := make([]bool, len(stateEntries))
	for _, same := range []func(I, S) bool{sameID, sameLabel} {
		for i, itemEntry := range itemEntries {
			for j, stateEntry := range stateEntries {
				if matches[i] == -1 && !matched[j] && same(itemEntry, stateEntry) {
					matches[i] = j
					matched[j] = true
				}
			}
		}
	}

	return matches
}

func toStateSectionsAndFieldsList(modelSections []model.ItemSection, modelFields []model.ItemField, stateSections []OnePasswordItemResourceSectionListModel) []OnePasswordItemResourceSectionListModel {
	sectionMatches := matchStateEntries(modelSections, stateSections,
		func(s model.ItemSection, state OnePasswordItemResourceSectionListModel) bool {
			return s.ID != "" && s.ID == state.ID.ValueString()
		},
		func(s model.ItemSection, state OnePasswordItemResourceSectionListModel) bool {
			return s.Label == state.Label.ValueString()
		},
	)

	for i, s := range modelSections {
		section := OnePasswordItemResourceSectionListModel{}
		posSection := sectionMatches[i]
		newSection := posSection == -1
		if !newSection {
			section = stateSections[posSection]
		}

		section.ID = setStringValue(s.ID)
		section.Label = setStringValuePreservingEmpty(s.Label, section.Label)

		var existingFields []OnePasswordItemResourceFieldModel
		if section.FieldList != nil {
			existingFields = section.FieldList
		}

		inSection := func(f model.ItemField) bool {
			return f.SectionID != "" && f.SectionID == s.ID
		}
		fieldMatches := matchStateEntries(modelFields, existingFields,
			func(f model.ItemField, state OnePasswordItemResourceFieldModel) bool {
				return inSection(f) && f.ID != "" && f.ID == state.ID.ValueString()
			},
			func(f model.ItemField, state OnePasswordItemResourceFieldModel) bool {
				return inSection(f) && f.Label == state.Label.ValueString()
			},
		)

		for i, f := range modelFields {
			if inSection(f) {
				stateField := OnePasswordItemResourceFieldModel{}
				posField := fieldMatches[i]
				newField := posField == -1
				if !newField {
					stateField = existingFields[posField]
				}

				stateField.ID = setStringValue(f.ID)
				stateField.Label = setStringValuePreservingEmpty(f.Label, stateField.Label)
				stateField.Type = setStringValue(string(f.Type))
				stateField.Value = setStringValuePreservingEmpty(f.Value, stateField.Value)

				if f.Recipe != nil {
					charSets := map[string]bool{}
					for _, s := range f.Recipe.CharacterSets {
						charSets[strings.ToLower(string(s))] = true
					}

					stateField.Recipe = []PasswordRecipeModel{{
						Length:  types.Int64Value(int64(f.Recipe.Length)),
						Digits:  types.BoolValue(charSets[strings.ToLower(string(model.CharacterSetDigits))]),
						Symbols: types.BoolValue(charSets[strings.ToLower(string(model.CharacterSetSymbols))]),
					}}
				}

				if newField {
					existingFields = append(existingFields, stateField)
				} else {
					existingFields[posField] = stateField
				}
			}
		}
		section.FieldList = existingFields

		if newSection {
			stateSections = append(stateSections, section)
		} else {
			stateSections[posSection] = section
		}
	}

	return stateSections
}

func toStateSectionsAndFieldsMap(item *model.Item, stateSectionMap map[string]OnePasswordItemResourceSectionMapModel) map[string]OnePasswordItemResourceSectionMapModel {
	sectionMap := make(map[string]OnePasswordItemResourceSectionMapModel)

	for _, modelSection := range item.Sections {
		section := OnePasswordItemResourceSectionMapModel{
			ID:       types.StringValue(modelSection.ID),
			FieldMap: make(map[string]OnePasswordItemResourceFieldMapModel),
		}

		for _, modelField := range item.Fields {
			// Only process fields that belong to this section
			if modelField.SectionID != modelSection.ID {
				continue
			}

			field := OnePasswordItemResourceFieldMapModel{
				ID:   setStringValue(modelField.ID),
				Type: setStringValue(string(modelField.Type)),
			}

			existingSection, sectionExists := stateSectionMap[modelSection.Label]
			if sectionExists {
				if existingField, fieldExists := existingSection.FieldMap[modelField.Label]; fieldExists {
					field.Value = setStringValuePreservingEmpty(modelField.Value, existingField.Value)
				} else {
					field.Value = setStringValuePreservingEmpty(modelField.Value, types.StringNull())
				}
			} else {
				field.Value = setStringValuePreservingEmpty(modelField.Value, types.StringNull())
			}

			if modelField.Recipe != nil {
				charSets := map[string]bool{}
				for _, s := range modelField.Recipe.CharacterSets {
					charSets[strings.ToLower(string(s))] = true
				}

				field.Recipe = &PasswordRecipeModel{
					Length:  types.Int64Value(int64(modelField.Recipe.Length)),
					Digits:  types.BoolValue(charSets[strings.ToLower(string(model.CharacterSetDigits))]),
					Symbols: types.BoolValue(charSets[strings.ToLower(string(model.CharacterSetSymbols))]),
				}
			} else if sectionExists {
				// If server didn't return a recipe - preserve from existing plan/state if available
				if existingField, fieldExists := existingSection.FieldMap[modelField.Label]; fieldExists {
					field.Recipe = existingField.Recipe
				}
			}

			section.FieldMap[modelField.Label] = field
		}

		sectionMap[modelSection.Label] = section
	}

	return sectionMap
}

func toStateTopLevelFields(modelFields []model.ItemField, state *OnePasswordItemResourceModel) {
	for _, f := range modelFields {
		switch f.Purpose {
		case model.FieldPurposeUsername:
			state.Username = setStringValuePreservingEmpty(f.Value, state.Username)
		case model.FieldPurposePassword:
			state.Password = setStringValuePreservingEmpty(f.Value, state.Password)
		case model.FieldPurposeNotes:
			state.NoteValue = setStringValuePreservingEmpty(f.Value, state.NoteValue)
		default:
			if f.SectionID == "" {
				switch f.Label {
				case "username":
					state.Username = setStringValuePreservingEmpty(f.Value, state.Username)
				case "password":
					state.Password = setStringValuePreservingEmpty(f.Value, state.Password)
				case "hostname", "server":
					state.Hostname = setStringValuePreservingEmpty(f.Value, state.Hostname)
				case "database":
					state.Database = setStringValuePreservingEmpty(f.Value, state.Database)
				case "port":
					state.Port = setStringValuePreservingEmpty(f.Value, state.Port)
				case "type":
					state.Type = setStringValue(f.Value)
				}
			}
		}
	}
}
