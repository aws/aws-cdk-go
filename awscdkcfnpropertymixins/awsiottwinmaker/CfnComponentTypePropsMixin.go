package awsiottwinmaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsiottwinmaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Use the `AWS::IoTTwinMaker::ComponentType` resource to declare a component type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var dataTypeProperty_ DataTypeProperty
//   var dataValueProperty_ DataValueProperty
//   var mergeStrategy IMergeStrategy
//   var relationshipValue interface{}
//
//   cfnComponentTypePropsMixin := awscdkcfnpropertymixins.Aws_iottwinmaker.NewCfnComponentTypePropsMixin(&CfnComponentTypeMixinProps{
//   	ComponentTypeId: jsii.String("componentTypeId"),
//   	CompositeComponentTypes: map[string]interface{}{
//   		"compositeComponentTypesKey": &CompositeComponentTypeProperty{
//   			ComponentTypeId: jsii.String("componentTypeId"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	ExtendsFrom: &[]*string{
//   		jsii.String("extendsFrom"),
//   	},
//   	Functions: map[string]interface{}{
//   		"functionsKey": &FunctionProperty{
//   			ImplementedBy: &DataConnectorProperty{
//   				IsNative: jsii.Boolean(false),
//   				Lambda: &LambdaFunctionProperty{
//   					Arn: jsii.String("arn"),
//   				},
//   			},
//   			RequiredProperties: &[]*string{
//   				jsii.String("requiredProperties"),
//   			},
//   			Scope: jsii.String("scope"),
//   		},
//   	},
//   	IsSingleton: jsii.Boolean(false),
//   	PropertyDefinitions: map[string]interface{}{
//   		"propertyDefinitionsKey": &PropertyDefinitionProperty{
//   			Configurations: map[string]*string{
//   				"configurationsKey": jsii.String("configurations"),
//   			},
//   			DataType: &DataTypeProperty{
//   				AllowedValues: &[]interface{}{
//   					&DataValueProperty{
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
//   				NestedType: dataTypeProperty_,
//   				Relationship: &RelationshipProperty{
//   					RelationshipType: jsii.String("relationshipType"),
//   					TargetComponentTypeId: jsii.String("targetComponentTypeId"),
//   				},
//   				Type: jsii.String("type"),
//   				UnitOfMeasure: jsii.String("unitOfMeasure"),
//   			},
//   			DefaultValue: &DataValueProperty{
//   				BooleanValue: jsii.Boolean(false),
//   				DoubleValue: jsii.Number(123),
//   				Expression: jsii.String("expression"),
//   				IntegerValue: jsii.Number(123),
//   				ListValue: &[]interface{}{
//   					dataValueProperty_,
//   				},
//   				LongValue: jsii.Number(123),
//   				MapValue: map[string]interface{}{
//   					"mapValueKey": dataValueProperty_,
//   				},
//   				RelationshipValue: relationshipValue,
//   				StringValue: jsii.String("stringValue"),
//   			},
//   			IsExternalId: jsii.Boolean(false),
//   			IsRequiredInEntity: jsii.Boolean(false),
//   			IsStoredExternally: jsii.Boolean(false),
//   			IsTimeSeries: jsii.Boolean(false),
//   		},
//   	},
//   	PropertyGroups: map[string]interface{}{
//   		"propertyGroupsKey": &PropertyGroupProperty{
//   			GroupType: jsii.String("groupType"),
//   			PropertyNames: &[]*string{
//   				jsii.String("propertyNames"),
//   			},
//   		},
//   	},
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	WorkspaceId: jsii.String("workspaceId"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iottwinmaker-componenttype.html
//
type CfnComponentTypePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnComponentTypeMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnComponentTypePropsMixin
type jsiiProxy_CfnComponentTypePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnComponentTypePropsMixin) Props() *CfnComponentTypeMixinProps {
	var returns *CfnComponentTypeMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnComponentTypePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::IoTTwinMaker::ComponentType`.
func NewCfnComponentTypePropsMixin(props *CfnComponentTypeMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnComponentTypePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnComponentTypePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnComponentTypePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iottwinmaker.CfnComponentTypePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::IoTTwinMaker::ComponentType`.
func NewCfnComponentTypePropsMixin_Override(c CfnComponentTypePropsMixin, props *CfnComponentTypeMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iottwinmaker.CfnComponentTypePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnComponentTypePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnComponentTypePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_iottwinmaker.CfnComponentTypePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnComponentTypePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_iottwinmaker.CfnComponentTypePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnComponentTypePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnComponentTypePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

