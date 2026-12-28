package awswafv2


// Filtering that specifies which web requests are kept in the logs and which are dropped, defined for a web ACL's `LoggingConfiguration` .
//
// You can filter on the rule action and on the web request labels that were applied by matching rules during web ACL evaluation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const loggingFilterProperty: wafv2.CfnLoggingConfigurationPropsMixin.LoggingFilterProperty = {
//     defaultBehavior: 'defaultBehavior',
//     filters: [{
//       behavior: 'behavior',
//       conditions: [{
//         actionCondition: {
//           action: 'action',
//         },
//         labelNameCondition: {
//           labelName: 'labelName',
//         },
//       }],
//       requirement: 'requirement',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-loggingconfiguration-loggingfilter.html
//
type CfnLoggingConfigurationPropsMixin_LoggingFilterProperty struct {
	// Default handling for logs that don't match any of the specified filtering conditions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-loggingconfiguration-loggingfilter.html#cfn-wafv2-loggingconfiguration-loggingfilter-defaultbehavior
	//
	DefaultBehavior *string `field:"optional" json:"defaultBehavior" yaml:"defaultBehavior"`
	// The filters that you want to apply to the logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-loggingconfiguration-loggingfilter.html#cfn-wafv2-loggingconfiguration-loggingfilter-filters
	//
	Filters interface{} `field:"optional" json:"filters" yaml:"filters"`
}

