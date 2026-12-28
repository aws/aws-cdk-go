package previewawsec2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ec2_mixins } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cfnInstanceConsoleLogsLogGroupProps: ec2_mixins.CfnInstanceConsoleLogsLogGroupProps = {
//     outputFormat: ec2_mixins.CfnInstanceConsoleLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [ec2_mixins.CfnInstanceConsoleLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnInstanceConsoleLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnInstanceConsoleLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnInstanceConsoleLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

