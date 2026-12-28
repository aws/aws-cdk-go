package awsrtbfabric


// Describes the settings for a link log.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const linkLogSettingsProperty: rtbfabric.CfnLinkPropsMixin.LinkLogSettingsProperty = {
//     applicationLogs: {
//       linkApplicationLogSampling: {
//         errorLog: 123,
//         filterLog: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-linklogsettings.html
//
type CfnLinkPropsMixin_LinkLogSettingsProperty struct {
	// Describes the configuration of a link application log.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-linklogsettings.html#cfn-rtbfabric-link-linklogsettings-applicationlogs
	//
	ApplicationLogs interface{} `field:"optional" json:"applicationLogs" yaml:"applicationLogs"`
}

