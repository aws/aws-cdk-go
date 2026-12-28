package previewawsec2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ec2_mixins } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cfnRouteServerPeerEventLogsFirehoseProps: ec2_mixins.CfnRouteServerPeerEventLogsFirehoseProps = {
//     outputFormat: ec2_mixins.CfnRouteServerPeerEventLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [ec2_mixins.CfnRouteServerPeerEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRouteServerPeerEventLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnRouteServerPeerEventLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRouteServerPeerEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

