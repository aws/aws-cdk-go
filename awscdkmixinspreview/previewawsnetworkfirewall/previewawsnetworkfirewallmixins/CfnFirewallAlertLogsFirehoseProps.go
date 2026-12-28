package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallAlertLogsFirehoseProps: networkfirewall_mixins.CfnFirewallAlertLogsFirehoseProps = {
//     outputFormat: networkfirewall_mixins.CfnFirewallAlertLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [networkfirewall_mixins.CfnFirewallAlertLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallAlertLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnFirewallAlertLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallAlertLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

