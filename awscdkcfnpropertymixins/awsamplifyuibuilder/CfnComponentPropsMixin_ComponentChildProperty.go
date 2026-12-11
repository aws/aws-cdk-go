package awsamplifyuibuilder


// The `ComponentChild` property specifies a nested UI configuration within a parent `Component` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var componentChildProperty_ ComponentChildProperty
//   var componentPropertyProperty_ ComponentPropertyProperty
//
//   componentChildProperty := &ComponentChildProperty{
//   	Children: &[]interface{}{
//   		componentChildProperty_,
//   	},
//   	ComponentType: jsii.String("componentType"),
//   	Events: map[string]interface{}{
//   		"eventsKey": &ComponentEventProperty{
//   			Action: jsii.String("action"),
//   			BindingEvent: jsii.String("bindingEvent"),
//   			Parameters: &ActionParametersProperty{
//   				Anchor: &ComponentPropertyProperty{
//   					BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					Bindings: map[string]interface{}{
//   						"bindingsKey": &FormBindingElementProperty{
//   							Element: jsii.String("element"),
//   							Property: jsii.String("property"),
//   						},
//   					},
//   					CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					ComponentName: jsii.String("componentName"),
//   					Concat: &[]interface{}{
//   						componentPropertyProperty_,
//   					},
//   					Condition: &ComponentConditionPropertyProperty{
//   						Else: componentPropertyProperty_,
//   						Field: jsii.String("field"),
//   						Operand: jsii.String("operand"),
//   						OperandType: jsii.String("operandType"),
//   						Operator: jsii.String("operator"),
//   						Property: jsii.String("property"),
//   						Then: componentPropertyProperty_,
//   					},
//   					Configured: jsii.Boolean(false),
//   					DefaultValue: jsii.String("defaultValue"),
//   					Event: jsii.String("event"),
//   					ImportedValue: jsii.String("importedValue"),
//   					Model: jsii.String("model"),
//   					Property: jsii.String("property"),
//   					Type: jsii.String("type"),
//   					UserAttribute: jsii.String("userAttribute"),
//   					Value: jsii.String("value"),
//   				},
//   				Fields: map[string]interface{}{
//   					"fieldsKey": &ComponentPropertyProperty{
//   						BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   							Field: jsii.String("field"),
//   							Property: jsii.String("property"),
//   						},
//   						Bindings: map[string]interface{}{
//   							"bindingsKey": &FormBindingElementProperty{
//   								Element: jsii.String("element"),
//   								Property: jsii.String("property"),
//   							},
//   						},
//   						CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   							Field: jsii.String("field"),
//   							Property: jsii.String("property"),
//   						},
//   						ComponentName: jsii.String("componentName"),
//   						Concat: &[]interface{}{
//   							componentPropertyProperty_,
//   						},
//   						Condition: &ComponentConditionPropertyProperty{
//   							Else: componentPropertyProperty_,
//   							Field: jsii.String("field"),
//   							Operand: jsii.String("operand"),
//   							OperandType: jsii.String("operandType"),
//   							Operator: jsii.String("operator"),
//   							Property: jsii.String("property"),
//   							Then: componentPropertyProperty_,
//   						},
//   						Configured: jsii.Boolean(false),
//   						DefaultValue: jsii.String("defaultValue"),
//   						Event: jsii.String("event"),
//   						ImportedValue: jsii.String("importedValue"),
//   						Model: jsii.String("model"),
//   						Property: jsii.String("property"),
//   						Type: jsii.String("type"),
//   						UserAttribute: jsii.String("userAttribute"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   				Global: &ComponentPropertyProperty{
//   					BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					Bindings: map[string]interface{}{
//   						"bindingsKey": &FormBindingElementProperty{
//   							Element: jsii.String("element"),
//   							Property: jsii.String("property"),
//   						},
//   					},
//   					CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					ComponentName: jsii.String("componentName"),
//   					Concat: &[]interface{}{
//   						componentPropertyProperty_,
//   					},
//   					Condition: &ComponentConditionPropertyProperty{
//   						Else: componentPropertyProperty_,
//   						Field: jsii.String("field"),
//   						Operand: jsii.String("operand"),
//   						OperandType: jsii.String("operandType"),
//   						Operator: jsii.String("operator"),
//   						Property: jsii.String("property"),
//   						Then: componentPropertyProperty_,
//   					},
//   					Configured: jsii.Boolean(false),
//   					DefaultValue: jsii.String("defaultValue"),
//   					Event: jsii.String("event"),
//   					ImportedValue: jsii.String("importedValue"),
//   					Model: jsii.String("model"),
//   					Property: jsii.String("property"),
//   					Type: jsii.String("type"),
//   					UserAttribute: jsii.String("userAttribute"),
//   					Value: jsii.String("value"),
//   				},
//   				Id: &ComponentPropertyProperty{
//   					BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					Bindings: map[string]interface{}{
//   						"bindingsKey": &FormBindingElementProperty{
//   							Element: jsii.String("element"),
//   							Property: jsii.String("property"),
//   						},
//   					},
//   					CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					ComponentName: jsii.String("componentName"),
//   					Concat: &[]interface{}{
//   						componentPropertyProperty_,
//   					},
//   					Condition: &ComponentConditionPropertyProperty{
//   						Else: componentPropertyProperty_,
//   						Field: jsii.String("field"),
//   						Operand: jsii.String("operand"),
//   						OperandType: jsii.String("operandType"),
//   						Operator: jsii.String("operator"),
//   						Property: jsii.String("property"),
//   						Then: componentPropertyProperty_,
//   					},
//   					Configured: jsii.Boolean(false),
//   					DefaultValue: jsii.String("defaultValue"),
//   					Event: jsii.String("event"),
//   					ImportedValue: jsii.String("importedValue"),
//   					Model: jsii.String("model"),
//   					Property: jsii.String("property"),
//   					Type: jsii.String("type"),
//   					UserAttribute: jsii.String("userAttribute"),
//   					Value: jsii.String("value"),
//   				},
//   				Model: jsii.String("model"),
//   				State: &MutationActionSetStateParameterProperty{
//   					ComponentName: jsii.String("componentName"),
//   					Property: jsii.String("property"),
//   					Set: &ComponentPropertyProperty{
//   						BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   							Field: jsii.String("field"),
//   							Property: jsii.String("property"),
//   						},
//   						Bindings: map[string]interface{}{
//   							"bindingsKey": &FormBindingElementProperty{
//   								Element: jsii.String("element"),
//   								Property: jsii.String("property"),
//   							},
//   						},
//   						CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   							Field: jsii.String("field"),
//   							Property: jsii.String("property"),
//   						},
//   						ComponentName: jsii.String("componentName"),
//   						Concat: &[]interface{}{
//   							componentPropertyProperty_,
//   						},
//   						Condition: &ComponentConditionPropertyProperty{
//   							Else: componentPropertyProperty_,
//   							Field: jsii.String("field"),
//   							Operand: jsii.String("operand"),
//   							OperandType: jsii.String("operandType"),
//   							Operator: jsii.String("operator"),
//   							Property: jsii.String("property"),
//   							Then: componentPropertyProperty_,
//   						},
//   						Configured: jsii.Boolean(false),
//   						DefaultValue: jsii.String("defaultValue"),
//   						Event: jsii.String("event"),
//   						ImportedValue: jsii.String("importedValue"),
//   						Model: jsii.String("model"),
//   						Property: jsii.String("property"),
//   						Type: jsii.String("type"),
//   						UserAttribute: jsii.String("userAttribute"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   				Target: &ComponentPropertyProperty{
//   					BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					Bindings: map[string]interface{}{
//   						"bindingsKey": &FormBindingElementProperty{
//   							Element: jsii.String("element"),
//   							Property: jsii.String("property"),
//   						},
//   					},
//   					CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					ComponentName: jsii.String("componentName"),
//   					Concat: &[]interface{}{
//   						componentPropertyProperty_,
//   					},
//   					Condition: &ComponentConditionPropertyProperty{
//   						Else: componentPropertyProperty_,
//   						Field: jsii.String("field"),
//   						Operand: jsii.String("operand"),
//   						OperandType: jsii.String("operandType"),
//   						Operator: jsii.String("operator"),
//   						Property: jsii.String("property"),
//   						Then: componentPropertyProperty_,
//   					},
//   					Configured: jsii.Boolean(false),
//   					DefaultValue: jsii.String("defaultValue"),
//   					Event: jsii.String("event"),
//   					ImportedValue: jsii.String("importedValue"),
//   					Model: jsii.String("model"),
//   					Property: jsii.String("property"),
//   					Type: jsii.String("type"),
//   					UserAttribute: jsii.String("userAttribute"),
//   					Value: jsii.String("value"),
//   				},
//   				Type: &ComponentPropertyProperty{
//   					BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					Bindings: map[string]interface{}{
//   						"bindingsKey": &FormBindingElementProperty{
//   							Element: jsii.String("element"),
//   							Property: jsii.String("property"),
//   						},
//   					},
//   					CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					ComponentName: jsii.String("componentName"),
//   					Concat: &[]interface{}{
//   						componentPropertyProperty_,
//   					},
//   					Condition: &ComponentConditionPropertyProperty{
//   						Else: componentPropertyProperty_,
//   						Field: jsii.String("field"),
//   						Operand: jsii.String("operand"),
//   						OperandType: jsii.String("operandType"),
//   						Operator: jsii.String("operator"),
//   						Property: jsii.String("property"),
//   						Then: componentPropertyProperty_,
//   					},
//   					Configured: jsii.Boolean(false),
//   					DefaultValue: jsii.String("defaultValue"),
//   					Event: jsii.String("event"),
//   					ImportedValue: jsii.String("importedValue"),
//   					Model: jsii.String("model"),
//   					Property: jsii.String("property"),
//   					Type: jsii.String("type"),
//   					UserAttribute: jsii.String("userAttribute"),
//   					Value: jsii.String("value"),
//   				},
//   				Url: &ComponentPropertyProperty{
//   					BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					Bindings: map[string]interface{}{
//   						"bindingsKey": &FormBindingElementProperty{
//   							Element: jsii.String("element"),
//   							Property: jsii.String("property"),
//   						},
//   					},
//   					CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   						Field: jsii.String("field"),
//   						Property: jsii.String("property"),
//   					},
//   					ComponentName: jsii.String("componentName"),
//   					Concat: &[]interface{}{
//   						componentPropertyProperty_,
//   					},
//   					Condition: &ComponentConditionPropertyProperty{
//   						Else: componentPropertyProperty_,
//   						Field: jsii.String("field"),
//   						Operand: jsii.String("operand"),
//   						OperandType: jsii.String("operandType"),
//   						Operator: jsii.String("operator"),
//   						Property: jsii.String("property"),
//   						Then: componentPropertyProperty_,
//   					},
//   					Configured: jsii.Boolean(false),
//   					DefaultValue: jsii.String("defaultValue"),
//   					Event: jsii.String("event"),
//   					ImportedValue: jsii.String("importedValue"),
//   					Model: jsii.String("model"),
//   					Property: jsii.String("property"),
//   					Type: jsii.String("type"),
//   					UserAttribute: jsii.String("userAttribute"),
//   					Value: jsii.String("value"),
//   				},
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	Properties: map[string]interface{}{
//   		"propertiesKey": &ComponentPropertyProperty{
//   			BindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   				Field: jsii.String("field"),
//   				Property: jsii.String("property"),
//   			},
//   			Bindings: map[string]interface{}{
//   				"bindingsKey": &FormBindingElementProperty{
//   					Element: jsii.String("element"),
//   					Property: jsii.String("property"),
//   				},
//   			},
//   			CollectionBindingProperties: &ComponentPropertyBindingPropertiesProperty{
//   				Field: jsii.String("field"),
//   				Property: jsii.String("property"),
//   			},
//   			ComponentName: jsii.String("componentName"),
//   			Concat: &[]interface{}{
//   				componentPropertyProperty_,
//   			},
//   			Condition: &ComponentConditionPropertyProperty{
//   				Else: componentPropertyProperty_,
//   				Field: jsii.String("field"),
//   				Operand: jsii.String("operand"),
//   				OperandType: jsii.String("operandType"),
//   				Operator: jsii.String("operator"),
//   				Property: jsii.String("property"),
//   				Then: componentPropertyProperty_,
//   			},
//   			Configured: jsii.Boolean(false),
//   			DefaultValue: jsii.String("defaultValue"),
//   			Event: jsii.String("event"),
//   			ImportedValue: jsii.String("importedValue"),
//   			Model: jsii.String("model"),
//   			Property: jsii.String("property"),
//   			Type: jsii.String("type"),
//   			UserAttribute: jsii.String("userAttribute"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	SourceId: jsii.String("sourceId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html
//
type CfnComponentPropsMixin_ComponentChildProperty struct {
	// The list of `ComponentChild` instances for this component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html#cfn-amplifyuibuilder-component-componentchild-children
	//
	Children interface{} `field:"optional" json:"children" yaml:"children"`
	// The type of the child component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html#cfn-amplifyuibuilder-component-componentchild-componenttype
	//
	ComponentType *string `field:"optional" json:"componentType" yaml:"componentType"`
	// Describes the events that can be raised on the child component.
	//
	// Use for the workflow feature in Amplify Studio that allows you to bind events and actions to components.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html#cfn-amplifyuibuilder-component-componentchild-events
	//
	Events interface{} `field:"optional" json:"events" yaml:"events"`
	// The name of the child component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html#cfn-amplifyuibuilder-component-componentchild-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Describes the properties of the child component.
	//
	// You can't specify `tags` as a valid property for `properties` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html#cfn-amplifyuibuilder-component-componentchild-properties
	//
	Properties interface{} `field:"optional" json:"properties" yaml:"properties"`
	// The unique ID of the child component in its original source system, such as Figma.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifyuibuilder-component-componentchild.html#cfn-amplifyuibuilder-component-componentchild-sourceid
	//
	SourceId *string `field:"optional" json:"sourceId" yaml:"sourceId"`
}

