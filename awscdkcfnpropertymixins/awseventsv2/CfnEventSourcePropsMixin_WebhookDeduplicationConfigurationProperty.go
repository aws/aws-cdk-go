package awseventsv2


// Deduplication settings for a webhook event source's events.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   webhookDeduplicationConfigurationProperty := &WebhookDeduplicationConfigurationProperty{
//   	DeduplicationType: jsii.String("deduplicationType"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookdeduplicationconfiguration.html
//
type CfnEventSourcePropsMixin_WebhookDeduplicationConfigurationProperty struct {
	// How EventBridge detects duplicate events.
	//
	// Valid values:
	// - CONTENT_BASED - Detects duplicates by a hash of the event content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-webhookdeduplicationconfiguration.html#cfn-eventsv2-eventsource-webhookdeduplicationconfiguration-deduplicationtype
	//
	DeduplicationType *string `field:"optional" json:"deduplicationType" yaml:"deduplicationType"`
}

