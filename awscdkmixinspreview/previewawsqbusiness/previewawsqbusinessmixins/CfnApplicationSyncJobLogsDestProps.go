package previewawsqbusinessmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   const cfnApplicationSyncJobLogsDestProps: qbusiness_mixins.CfnApplicationSyncJobLogsDestProps = {
//     recordFields: [qbusiness_mixins.CfnApplicationSyncJobLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationSyncJobLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationSyncJobLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

