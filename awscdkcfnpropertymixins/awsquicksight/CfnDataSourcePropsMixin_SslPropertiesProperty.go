package awsquicksight


// Secure Socket Layer (SSL) properties that apply when Quick Sight connects to your underlying data source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sslPropertiesProperty: quicksight.CfnDataSourcePropsMixin.SslPropertiesProperty = {
//     disableSsl: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-sslproperties.html
//
type CfnDataSourcePropsMixin_SslPropertiesProperty struct {
	// A Boolean option to control whether SSL should be disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-sslproperties.html#cfn-quicksight-datasource-sslproperties-disablessl
	//
	// Default: - false.
	//
	DisableSsl interface{} `field:"optional" json:"disableSsl" yaml:"disableSsl"`
}

