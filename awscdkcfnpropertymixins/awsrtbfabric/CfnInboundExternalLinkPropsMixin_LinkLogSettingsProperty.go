package awsrtbfabric


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const linkLogSettingsProperty: rtbfabric.CfnInboundExternalLinkPropsMixin.LinkLogSettingsProperty = {
//     applicationLogs: {
//       linkApplicationLogSampling: {
//         errorLog: 123,
//         filterLog: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-inboundexternallink-linklogsettings.html
//
type CfnInboundExternalLinkPropsMixin_LinkLogSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-inboundexternallink-linklogsettings.html#cfn-rtbfabric-inboundexternallink-linklogsettings-applicationlogs
	//
	ApplicationLogs interface{} `field:"optional" json:"applicationLogs" yaml:"applicationLogs"`
}

