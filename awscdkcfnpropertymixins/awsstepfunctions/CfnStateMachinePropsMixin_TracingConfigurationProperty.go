package awsstepfunctions


// Selects whether or not the state machine's AWS X-Ray tracing is enabled.
//
// To configure your state machine to send trace data to X-Ray, set `Enabled` to `true` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_stepfunctions as stepfunctions } from '@aws-cdk/cfn-property-mixins';
//   const tracingConfigurationProperty: stepfunctions.CfnStateMachinePropsMixin.TracingConfigurationProperty = {
//     enabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-stepfunctions-statemachine-tracingconfiguration.html
//
type CfnStateMachinePropsMixin_TracingConfigurationProperty struct {
	// When set to `true` , X-Ray tracing is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-stepfunctions-statemachine-tracingconfiguration.html#cfn-stepfunctions-statemachine-tracingconfiguration-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

