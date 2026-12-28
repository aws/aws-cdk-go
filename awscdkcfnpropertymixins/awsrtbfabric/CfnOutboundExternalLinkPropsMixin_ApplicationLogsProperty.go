package awsrtbfabric


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const applicationLogsProperty: rtbfabric.CfnOutboundExternalLinkPropsMixin.ApplicationLogsProperty = {
//     linkApplicationLogSampling: {
//       errorLog: 123,
//       filterLog: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-outboundexternallink-applicationlogs.html
//
type CfnOutboundExternalLinkPropsMixin_ApplicationLogsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-outboundexternallink-applicationlogs.html#cfn-rtbfabric-outboundexternallink-applicationlogs-linkapplicationlogsampling
	//
	LinkApplicationLogSampling interface{} `field:"optional" json:"linkApplicationLogSampling" yaml:"linkApplicationLogSampling"`
}

