package awsiottwinmaker


// Properties for defining a `CfnEntity`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var dataValueProperty_ DataValueProperty
//   var definition interface{}
//   var error interface{}
//   var relationshipValue interface{}
//
//   cfnEntityProps := &CfnEntityProps{
//   	EntityName: jsii.String("entityName"),
//   	WorkspaceId: jsii.String("workspaceId"),
//
//   	// the properties below are optional
//   	Components: map[string]interface{}{
//   		"componentsKey": &ComponentProperty{
//   			ComponentName: jsii.String("componentName"),
//   			ComponentTypeId: jsii.String("componentTypeId"),
//   			DefinedIn: jsii.String("definedIn"),
//   			Description: jsii.String("description"),
//   			Properties: map[string]interface{}{
//   				"propertiesKey": &PropertyProperty{
//   					Definition: definition,
//   					Value: &DataValueProperty{
//   						BooleanValue: jsii.Boolean(false),
//   						DoubleValue: jsii.Number(123),
//   						Expression: jsii.String("expression"),
//   						IntegerValue: jsii.Number(123),
//   						ListValue: &[]interface{}{
//   							dataValueProperty_,
//   						},
//   						LongValue: jsii.Number(123),
//   						MapValue: map[string]interface{}{
//   							"mapValueKey": dataValueProperty_,
//   						},
//   						RelationshipValue: relationshipValue,
//   						StringValue: jsii.String("stringValue"),
//   					},
//   				},
//   			},
//   			PropertyGroups: map[string]interface{}{
//   				"propertyGroupsKey": &PropertyGroupProperty{
//   					GroupType: jsii.String("groupType"),
//   					PropertyNames: &[]*string{
//   						jsii.String("propertyNames"),
//   					},
//   				},
//   			},
//   			Status: &StatusProperty{
//   				Error: error,
//   				State: jsii.String("state"),
//   			},
//   		},
//   	},
//   	CompositeComponents: map[string]interface{}{
//   		"compositeComponentsKey": &CompositeComponentProperty{
//   			ComponentName: jsii.String("componentName"),
//   			ComponentPath: jsii.String("componentPath"),
//   			ComponentTypeId: jsii.String("componentTypeId"),
//   			Description: jsii.String("description"),
//   			Properties: map[string]interface{}{
//   				"propertiesKey": &PropertyProperty{
//   					Definition: definition,
//   					Value: &DataValueProperty{
//   						BooleanValue: jsii.Boolean(false),
//   						DoubleValue: jsii.Number(123),
//   						Expression: jsii.String("expression"),
//   						IntegerValue: jsii.Number(123),
//   						ListValue: &[]interface{}{
//   							dataValueProperty_,
//   						},
//   						LongValue: jsii.Number(123),
//   						MapValue: map[string]interface{}{
//   							"mapValueKey": dataValueProperty_,
//   						},
//   						RelationshipValue: relationshipValue,
//   						StringValue: jsii.String("stringValue"),
//   					},
//   				},
//   			},
//   			PropertyGroups: map[string]interface{}{
//   				"propertyGroupsKey": &PropertyGroupProperty{
//   					GroupType: jsii.String("groupType"),
//   					PropertyNames: &[]*string{
//   						jsii.String("propertyNames"),
//   					},
//   				},
//   			},
//   			Status: &StatusProperty{
//   				Error: error,
//   				State: jsii.String("state"),
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	EntityId: jsii.String("entityId"),
//   	ParentEntityId: jsii.String("parentEntityId"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html
//
type CfnEntityProps struct {
	// The entity name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-entityname
	//
	EntityName *string `field:"required" json:"entityName" yaml:"entityName"`
	// The ID of the workspace that contains the entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-workspaceid
	//
	WorkspaceId *string `field:"required" json:"workspaceId" yaml:"workspaceId"`
	// An object that maps strings to the components in the entity.
	//
	// Each string in the mapping must be unique to this object.
	//
	// For information on the component object see the [component](https://docs.aws.amazon.com//iot-twinmaker/latest/apireference/API_ComponentResponse.html) API reference.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-components
	//
	Components interface{} `field:"optional" json:"components" yaml:"components"`
	// Maps string to `compositeComponent` updates in the request.
	//
	// Each key of the map represents the `componentPath` of the `compositeComponent` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-compositecomponents
	//
	CompositeComponents interface{} `field:"optional" json:"compositeComponents" yaml:"compositeComponents"`
	// The description of the entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The ID of the entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-entityid
	//
	EntityId *string `field:"optional" json:"entityId" yaml:"entityId"`
	// The ID of the parent entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-parententityid
	//
	ParentEntityId *string `field:"optional" json:"parentEntityId" yaml:"parentEntityId"`
	// Metadata that you can use to manage the entity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-entity.html#cfn-iottwinmaker-entity-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

