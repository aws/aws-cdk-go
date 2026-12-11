package awsamplifyuibuilder


// Properties for defining a `CfnForm`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var formInputValuePropertyProperty_ FormInputValuePropertyProperty
//
//   cfnFormProps := &CfnFormProps{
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
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				DefaultChecked: jsii.Boolean(false),
//   				DefaultCountryCode: jsii.String("defaultCountryCode"),
//   				DefaultValue: jsii.String("defaultValue"),
//   				DescriptiveText: jsii.String("descriptiveText"),
//   				FileUploaderConfig: &FileUploaderFieldConfigProperty{
//   					AcceptedFileTypes: &[]*string{
//   						jsii.String("acceptedFileTypes"),
//   					},
//   					AccessLevel: jsii.String("accessLevel"),
//
//   					// the properties below are optional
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
//   				Value: jsii.String("value"),
//   				ValueMappings: &ValueMappingsProperty{
//   					Values: &[]interface{}{
//   						&ValueMappingProperty{
//   							Value: &FormInputValuePropertyProperty{
//   								BindingProperties: &FormInputValuePropertyBindingPropertiesProperty{
//   									Property: jsii.String("property"),
//
//   									// the properties below are optional
//   									Field: jsii.String("field"),
//   								},
//   								Concat: &[]interface{}{
//   									formInputValuePropertyProperty_,
//   								},
//   								Value: jsii.String("value"),
//   							},
//
//   							// the properties below are optional
//   							DisplayValue: &FormInputValuePropertyProperty{
//   								BindingProperties: &FormInputValuePropertyBindingPropertiesProperty{
//   									Property: jsii.String("property"),
//
//   									// the properties below are optional
//   									Field: jsii.String("field"),
//   								},
//   								Concat: &[]interface{}{
//   									formInputValuePropertyProperty_,
//   								},
//   								Value: jsii.String("value"),
//   							},
//   						},
//   					},
//
//   					// the properties below are optional
//   					BindingProperties: map[string]interface{}{
//   						"bindingPropertiesKey": &FormInputBindingPropertiesValueProperty{
//   							BindingProperties: &FormInputBindingPropertiesValuePropertiesProperty{
//   								Model: jsii.String("model"),
//   							},
//   							Type: jsii.String("type"),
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
//   					Type: jsii.String("type"),
//
//   					// the properties below are optional
//   					NumValues: &[]interface{}{
//   						jsii.Number(123),
//   					},
//   					StrValues: &[]*string{
//   						jsii.String("strValues"),
//   					},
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
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			Excluded: jsii.Boolean(false),
//   			Level: jsii.Number(123),
//   			Orientation: jsii.String("orientation"),
//   			Position: &FieldPositionProperty{
//   				Below: jsii.String("below"),
//   				Fixed: jsii.String("fixed"),
//   				RightOf: jsii.String("rightOf"),
//   			},
//   			Text: jsii.String("text"),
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
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html
//
type CfnFormProps struct {
	// The unique ID of the Amplify app associated with the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-appid
	//
	AppId *string `field:"optional" json:"appId" yaml:"appId"`
	// The `FormCTA` object that stores the call to action configuration for the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-cta
	//
	Cta interface{} `field:"optional" json:"cta" yaml:"cta"`
	// The type of data source to use to create the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-datatype
	//
	DataType interface{} `field:"optional" json:"dataType" yaml:"dataType"`
	// The name of the backend environment that is a part of the Amplify app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-environmentname
	//
	EnvironmentName *string `field:"optional" json:"environmentName" yaml:"environmentName"`
	// The configuration information for the form's fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-fields
	//
	Fields interface{} `field:"optional" json:"fields" yaml:"fields"`
	// Specifies whether to perform a create or update action on the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-formactiontype
	//
	FormActionType *string `field:"optional" json:"formActionType" yaml:"formActionType"`
	// Specifies an icon or decoration to display on the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-labeldecorator
	//
	LabelDecorator *string `field:"optional" json:"labelDecorator" yaml:"labelDecorator"`
	// The name of the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The schema version of the form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-schemaversion
	//
	SchemaVersion *string `field:"optional" json:"schemaVersion" yaml:"schemaVersion"`
	// The configuration information for the visual helper elements for the form.
	//
	// These elements are not associated with any data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-sectionalelements
	//
	SectionalElements interface{} `field:"optional" json:"sectionalElements" yaml:"sectionalElements"`
	// The configuration for the form's style.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-style
	//
	Style interface{} `field:"optional" json:"style" yaml:"style"`
	// One or more key-value pairs to use when tagging the form data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifyuibuilder-form.html#cfn-amplifyuibuilder-form-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

