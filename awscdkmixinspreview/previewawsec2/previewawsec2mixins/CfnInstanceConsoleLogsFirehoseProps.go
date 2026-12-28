package previewawsec2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ec2_mixins } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cfnInstanceConsoleLogsFirehoseProps: ec2_mixins.CfnInstanceConsoleLogsFirehoseProps = {
//     outputFormat: ec2_mixins.CfnInstanceConsoleLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [ec2_mixins.CfnInstanceConsoleLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnInstanceConsoleLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnInstanceConsoleLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnInstanceConsoleLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

