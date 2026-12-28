package awsquicksight


// The option that determines the decimal places configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const decimalPlacesConfigurationProperty: quicksight.CfnTemplatePropsMixin.DecimalPlacesConfigurationProperty = {
//     decimalPlaces: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-decimalplacesconfiguration.html
//
type CfnTemplatePropsMixin_DecimalPlacesConfigurationProperty struct {
	// The values of the decimal places.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-decimalplacesconfiguration.html#cfn-quicksight-template-decimalplacesconfiguration-decimalplaces
	//
	DecimalPlaces *float64 `field:"optional" json:"decimalPlaces" yaml:"decimalPlaces"`
}

