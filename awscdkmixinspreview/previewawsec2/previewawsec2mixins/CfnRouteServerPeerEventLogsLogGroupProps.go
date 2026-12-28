package previewawsec2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ec2_mixins } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cfnRouteServerPeerEventLogsLogGroupProps: ec2_mixins.CfnRouteServerPeerEventLogsLogGroupProps = {
//     outputFormat: ec2_mixins.CfnRouteServerPeerEventLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [ec2_mixins.CfnRouteServerPeerEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRouteServerPeerEventLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnRouteServerPeerEventLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRouteServerPeerEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

