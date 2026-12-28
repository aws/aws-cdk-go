package awsses


// An object that defines an Amazon CloudWatch destination for email events.
//
// You can use Amazon CloudWatch to monitor and gain insights on your email sending metrics.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cloudWatchDestinationProperty: ses.CfnConfigurationSetEventDestinationPropsMixin.CloudWatchDestinationProperty = {
//     dimensionConfigurations: [{
//       defaultDimensionValue: 'defaultDimensionValue',
//       dimensionName: 'dimensionName',
//       dimensionValueSource: 'dimensionValueSource',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationseteventdestination-cloudwatchdestination.html
//
type CfnConfigurationSetEventDestinationPropsMixin_CloudWatchDestinationProperty struct {
	// An array of objects that define the dimensions to use when you send email events to Amazon CloudWatch.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationseteventdestination-cloudwatchdestination.html#cfn-ses-configurationseteventdestination-cloudwatchdestination-dimensionconfigurations
	//
	DimensionConfigurations interface{} `field:"optional" json:"dimensionConfigurations" yaml:"dimensionConfigurations"`
}

