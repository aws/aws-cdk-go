package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentDatabaseLogsDestProps: amplifygen3_mixins.CfnEnvironmentDatabaseLogsDestProps = {
//     recordFields: [amplifygen3_mixins.CfnEnvironmentDatabaseLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEnvironmentDatabaseLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentDatabaseLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

