package awsses


// The overall confidence threshold settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const overallConfidenceThresholdProperty: ses.CfnConfigurationSetPropsMixin.OverallConfidenceThresholdProperty = {
//     confidenceVerdictThreshold: 'confidenceVerdictThreshold',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationset-overallconfidencethreshold.html
//
type CfnConfigurationSetPropsMixin_OverallConfidenceThresholdProperty struct {
	// The confidence verdict threshold level.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationset-overallconfidencethreshold.html#cfn-ses-configurationset-overallconfidencethreshold-confidenceverdictthreshold
	//
	ConfidenceVerdictThreshold *string `field:"optional" json:"confidenceVerdictThreshold" yaml:"confidenceVerdictThreshold"`
}

