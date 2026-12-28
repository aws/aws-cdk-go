package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallAllowLogsFirehoseProps: networkfirewall_mixins.CfnFirewallAllowLogsFirehoseProps = {
//     outputFormat: networkfirewall_mixins.CfnFirewallAllowLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [networkfirewall_mixins.CfnFirewallAllowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallAllowLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnFirewallAllowLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallAllowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

