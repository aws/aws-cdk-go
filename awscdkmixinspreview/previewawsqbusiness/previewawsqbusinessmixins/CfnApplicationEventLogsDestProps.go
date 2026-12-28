package previewawsqbusinessmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   const cfnApplicationEventLogsDestProps: qbusiness_mixins.CfnApplicationEventLogsDestProps = {
//     recordFields: [qbusiness_mixins.CfnApplicationEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationEventLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

