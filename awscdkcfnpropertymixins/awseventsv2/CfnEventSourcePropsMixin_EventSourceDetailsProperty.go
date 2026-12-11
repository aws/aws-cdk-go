package awseventsv2


// Values Amazon EventBridge generated for the event source that depend on its type.
//
// Only the member for the event source's type is set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   eventSourceDetailsProperty := &EventSourceDetailsProperty{
//   	WebhookDetails: &WebhookDetailsProperty{
//   		SecretArn: jsii.String("secretArn"),
//   		WebhookUrl: jsii.String("webhookUrl"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourcedetails.html
//
type CfnEventSourcePropsMixin_EventSourceDetailsProperty struct {
	// Values Amazon EventBridge generated for a webhook event source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-eventsource-eventsourcedetails.html#cfn-eventsv2-eventsource-eventsourcedetails-webhookdetails
	//
	WebhookDetails interface{} `field:"optional" json:"webhookDetails" yaml:"webhookDetails"`
}

