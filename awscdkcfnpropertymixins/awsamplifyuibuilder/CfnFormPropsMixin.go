package awsamplifyuibuilder

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsamplifyuibuilder/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The AWS::AmplifyUIBuilder::Form resource specifies all of the information that is required to create a form.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var formInputValuePropertyProperty_ FormInputValuePropertyProperty
//   var mergeStrategy IMergeStrategy
//
//   cfnFormPropsMixin := awscdkcfnpropertymixins.Aws_amplifyuibuilder.NewCfnFormPropsMixin(&CfnFormMixinProps{
//   	AppId: jsii.String("appId"),
//   	Cta: &FormCTAProperty{
//   		Cancel: &FormButtonProperty{
//   			Children: jsii.String("children"),
//   			Excluded: jsii.Boolean(false),
//   			Position: &FieldPositionProperty{
//   				Below: jsii.String("below"),
//   				Fixed: jsii.String("fixed"),
//   				RightOf: jsii.String("rightOf"),
//   			},
//   		},
//   		Clear: &FormButtonProperty{
//   			Children: jsii.String("children"),
//   			Excluded: jsii.Boolean(false),
//   			Position: &FieldPositionProperty{
//   				Below: jsii.String("below"),
//   				Fixed: jsii.String("fixed"),
//   				RightOf: jsii.String("rightOf"),
//   			},
//   		},
//   		Position: jsii.String("position"),
//   		Submit: &FormButtonProperty{
//   			Children: jsii.String("children"),
//   			Excluded: jsii.Boolean(false),
//   			Position: &FieldPositionProperty{
//   				Below: jsii.String("below"),
//   				Fixed: jsii.String("fixed"),
//   				RightOf: jsii.String("rightOf"),
//   			},
//   		},
//   	},
//   	DataType: &FormDataTypeConfigProperty{
//   		DataSourceType: jsii.String("dataSourceType"),
//   		DataTypeName: jsii.String("dataTypeName"),
//   	},
//   	EnvironmentName: jsii.String("environmentName"),
//   	Fields: map[string]interface{}{
//   		"fieldsKey": &FieldConfigProperty{
//   			Excluded: jsii.Boolean(false),
//   			InputType: &FieldInputConfigProperty{
//   				DefaultChecked: jsii.Boolean(false),
//   				DefaultCountryCode: jsii.String("defaultCountryCode"),
//   				DefaultValue: jsii.String("defaultValue"),
//   				DescriptiveText: jsii.String("descriptiveText"),
//   				FileUploaderConfig: &FileUploaderFieldConfigProperty{
//   					AcceptedFileTypes: &[]*string{
//   						jsii.String("acceptedFileTypes"),
//   					},
//   					AccessLevel: jsii.String("accessLevel"),
//   					IsResumable: jsii.Boolean(false),
//   					MaxFileCount: jsii.Number(123),
//   					MaxSize: jsii.Number(123),
//   					ShowThumbnails: jsii.Boolean(false),
//   				},
//   				IsArray: jsii.Boolean(false),
//   				MaxValue: jsii.Number(123),
//   				MinValue: jsii.Number(123),
//   				Name: jsii.String("name"),
//   				Placeholder: jsii.String("placeholder"),
//   				ReadOnly: jsii.Boolean(false),
//   				Required: jsii.Boolean(false),
//   				Step: jsii.Number(123),
//   				Type: jsii.String("type"),
//   				Value: jsii.String("value"),
//   				ValueMappings: &ValueMappingsProperty{
//   					BindingProperties: map[string]interface{}{
//   						"bindingPropertiesKey": &FormInputBindingPropertiesValueProperty{
//   							BindingProperties: &FormInputBindingPropertiesValuePropertiesProperty{
//   								Model: jsii.String("model"),
//   							},
//   							Type: jsii.String("type"),
//   						},
//   					},
//   					Values: &[]interface{}{
//   						&ValueMappingProperty{
//   							DisplayValue: &FormInputValuePropertyProperty{
//   								BindingProperties: &FormInputValuePropertyBindingPropertiesProperty{
//   									Field: jsii.String("field"),
//   									Property: jsii.String("property"),
//   								},
//   								Concat: &[]interface{}{
//   									formInputValuePropertyProperty_,
//   								},
//   								Value: jsii.String("value"),
//   							},
//   							Value: &FormInputValuePropertyProperty{
//   								BindingProperties: &FormInputValuePropertyBindingPropertiesProperty{
//   									Field: jsii.String("field"),
//   									Property: jsii.String("property"),
//   								},
//   								Concat: &[]interface{}{
//   									formInputValuePropertyProperty_,
//   								},
//   								Value: jsii.String("value"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   			Label: jsii.String("label"),
//   			Position: &FieldPositionProperty{
//   				Below: jsii.String("below"),
//   				Fixed: jsii.String("fixed"),
//   				RightOf: jsii.String("rightOf"),
//   			},
//   			Validations: &[]interface{}{
//   				&FieldValidationConfigurationProperty{
//   					NumValues: &[]interface{}{
//   						jsii.Number(123),
//   					},
//   					StrValues: &[]*string{
//   						jsii.String("strValues"),
//   					},
//   					Type: jsii.String("type"),
//   					ValidationMessage: jsii.String("validationMessage"),
//   				},
//   			},
//   		},
//   	},
//   	FormActionType: jsii.String("formActionType"),
//   	LabelDecorator: jsii.String("labelDecorator"),
//   	Name: jsii.String("name"),
//   	SchemaVersion: jsii.String("schemaVersion"),
//   	SectionalElements: map[string]interface{}{
//   		"sectionalElementsKey": &SectionalElementProperty{
//   			Excluded: jsii.Boolean(false),
//   			Level: jsii.Number(123),
//   			Orientation: jsii.String("orientation"),
//   			Position: &FieldPositionProperty{
//   				Below: jsii.String("below"),
//   				Fixed: jsii.String("fixed"),
//   				RightOf: jsii.String("rightOf"),
//   			},
//   			Text: jsii.String("text"),
//   			Type: jsii.String("type"),
//   		},
//   	},
//   	Style: &FormStyleProperty{
//   		HorizontalGap: &FormStyleConfigProperty{
//   			TokenReference: jsii.String("tokenReference"),
//   			Value: jsii.String("value"),
//   		},
//   		OuterPadding: &FormStyleConfigProperty{
//   			TokenReference: jsii.String("tokenReference"),
//   			Value: jsii.String("value"),
//   		},
//   		VerticalGap: &FormStyleConfigProperty{
//   			TokenReference: jsii.String("tokenReference"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html
//
type CfnFormPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnFormMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnFormPropsMixin
type jsiiProxy_CfnFormPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnFormPropsMixin) Props() *CfnFormMixinProps {
	var returns *CfnFormMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnFormPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AmplifyUIBuilder::Form`.
func NewCfnFormPropsMixin(props *CfnFormMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnFormPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnFormPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnFormPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifyuibuilder.CfnFormPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AmplifyUIBuilder::Form`.
func NewCfnFormPropsMixin_Override(c CfnFormPropsMixin, props *CfnFormMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifyuibuilder.CfnFormPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnFormPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnFormPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_amplifyuibuilder.CfnFormPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnFormPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_amplifyuibuilder.CfnFormPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnFormPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnFormPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

