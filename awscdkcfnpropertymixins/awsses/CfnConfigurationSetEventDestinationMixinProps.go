package awsses


// Properties for CfnConfigurationSetEventDestinationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnConfigurationSetEventDestinationMixinProps: ses.CfnConfigurationSetEventDestinationMixinProps = {
//     configurationSetName: 'configurationSetName',
//     eventDestination: {
//       cloudWatchDestination: {
//         dimensionConfigurations: [{
//           defaultDimensionValue: 'defaultDimensionValue',
//           dimensionName: 'dimensionName',
//           dimensionValueSource: 'dimensionValueSource',
//         }],
//       },
//       enabled: false,
//       eventBridgeDestination: {
//         eventBusArn: 'eventBusArn',
//       },
//       kinesisFirehoseDestination: {
//         deliveryStreamArn: 'deliveryStreamArn',
//         iamRoleArn: 'iamRoleArn',
//       },
//       matchingEventTypes: ['matchingEventTypes'],
//       name: 'name',
//       snsDestination: {
//         topicArn: 'topicArn',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationseteventdestination.html
//
type CfnConfigurationSetEventDestinationMixinProps struct {
	// The name of the configuration set that contains the event destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationseteventdestination.html#cfn-ses-configurationseteventdestination-configurationsetname
	//
	ConfigurationSetName interface{} `field:"optional" json:"configurationSetName" yaml:"configurationSetName"`
	// An object that defines the event destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationseteventdestination.html#cfn-ses-configurationseteventdestination-eventdestination
	//
	EventDestination interface{} `field:"optional" json:"eventDestination" yaml:"eventDestination"`
}

