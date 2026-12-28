package awseventsv2


// Log settings for the webhook requests an event source receives.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   logConfigurationProperty := &LogConfigurationProperty{
//   	IncludePayload: jsii.String("includePayload"),
//   	Level: jsii.String("level"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-logconfiguration.html
//
type CfnEventSourcePropsMixin_LogConfigurationProperty struct {
	// Specifies whether the webhook request payload is included in emitted log records.
	//
	// Valid values:
	// - FULL - The payload is included in every emitted record.
	// - ON_ERROR_ONLY - The payload is included only in error records.
	//
	// If you do not specify a value, EventBridge uses ON_ERROR_ONLY.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-logconfiguration.html#cfn-eventsv2-eventsource-logconfiguration-includepayload
	//
	IncludePayload *string `field:"optional" json:"includePayload" yaml:"includePayload"`
	// The minimum level of the log records EventBridge emits.
	//
	// Valid values:
	// - OFF - No log records are emitted.
	// - ERROR - Only error records are emitted.
	// - INFO - Error and informational records are emitted.
	//
	// If you do not specify a level, EventBridge uses OFF.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-logconfiguration.html#cfn-eventsv2-eventsource-logconfiguration-level
	//
	Level *string `field:"optional" json:"level" yaml:"level"`
}

