package previewawsdsqlmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as dsql_mixins } from '@aws-cdk/mixins-preview/aws-dsql';
//   const cfnClusterAuditLogsDestProps: dsql_mixins.CfnClusterAuditLogsDestProps = {
//     recordFields: [dsql_mixins.CfnClusterAuditLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterAuditLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAuditLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

