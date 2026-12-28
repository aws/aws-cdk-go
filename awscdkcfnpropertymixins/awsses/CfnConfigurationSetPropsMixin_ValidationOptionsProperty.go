package awsses


// An object that contains information about the validation options for your account.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const validationOptionsProperty: ses.CfnConfigurationSetPropsMixin.ValidationOptionsProperty = {
//     conditionThreshold: {
//       conditionThresholdEnabled: 'conditionThresholdEnabled',
//       overallConfidenceThreshold: {
//         confidenceVerdictThreshold: 'confidenceVerdictThreshold',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationset-validationoptions.html
//
type CfnConfigurationSetPropsMixin_ValidationOptionsProperty struct {
	// The condition threshold settings for suppression validation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationset-validationoptions.html#cfn-ses-configurationset-validationoptions-conditionthreshold
	//
	ConditionThreshold interface{} `field:"optional" json:"conditionThreshold" yaml:"conditionThreshold"`
}

