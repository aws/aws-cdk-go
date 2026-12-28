package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentBackendAccessLogsDestProps: amplifygen3_mixins.CfnEnvironmentBackendAccessLogsDestProps = {
//     recordFields: [amplifygen3_mixins.CfnEnvironmentBackendAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEnvironmentBackendAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentBackendAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

