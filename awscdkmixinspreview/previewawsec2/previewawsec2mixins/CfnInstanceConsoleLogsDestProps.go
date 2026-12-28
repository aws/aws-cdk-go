package previewawsec2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ec2_mixins } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cfnInstanceConsoleLogsDestProps: ec2_mixins.CfnInstanceConsoleLogsDestProps = {
//     recordFields: [ec2_mixins.CfnInstanceConsoleLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnInstanceConsoleLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnInstanceConsoleLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

