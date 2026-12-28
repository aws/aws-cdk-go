package awsrtbfabric


// Describes the configuration of a link application log.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const applicationLogsProperty: rtbfabric.CfnLinkPropsMixin.ApplicationLogsProperty = {
//     linkApplicationLogSampling: {
//       errorLog: 123,
//       filterLog: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-applicationlogs.html
//
type CfnLinkPropsMixin_ApplicationLogsProperty struct {
	// Describes a link application log sample.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-applicationlogs.html#cfn-rtbfabric-link-applicationlogs-linkapplicationlogsampling
	//
	LinkApplicationLogSampling interface{} `field:"optional" json:"linkApplicationLogSampling" yaml:"linkApplicationLogSampling"`
}

