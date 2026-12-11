package awseventsv2

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnEventSource`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnEventSourceProps := &CfnEventSourceProps{
//   	Configuration: &EventSourceConfigurationProperty{
//   		AwsServiceEventsConfiguration: &AwsServiceEventsConfigurationProperty{
//   			AwsService: jsii.String("awsService"),
//
//   			// the properties below are optional
//   			OnFailureConfiguration: &OnFailureConfigurationProperty{
//   				Arn: jsii.String("arn"),
//   			},
//   			Pattern: jsii.String("pattern"),
//   		},
//   		PartnerEventsConfiguration: &PartnerEventsConfigurationProperty{
//   			PartnerEventSourceArn: jsii.String("partnerEventSourceArn"),
//
//   			// the properties below are optional
//   			OnFailureConfiguration: &OnFailureConfigurationProperty{
//   				Arn: jsii.String("arn"),
//   			},
//   			PartnerBusKmsKeyIdentifier: jsii.String("partnerBusKmsKeyIdentifier"),
//   			Pattern: jsii.String("pattern"),
//   		},
//   		WebhookEventsConfiguration: &WebhookEventsConfigurationProperty{
//   			AuthConfiguration: &WebhookAuthConfigurationProperty{
//   				BasicHttpAuthConfiguration: &WebhookBasicHttpAuthConfigurationProperty{
//   					Password: jsii.String("password"),
//   					Username: jsii.String("username"),
//   				},
//   				HmacAuthConfiguration: &WebhookHmacAuthConfigurationProperty{
//   					Algorithm: jsii.String("algorithm"),
//   					Encoding: jsii.String("encoding"),
//   					SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   					SignedMessageComposition: jsii.String("signedMessageComposition"),
//
//   					// the properties below are optional
//   					Delimiter: jsii.String("delimiter"),
//   					MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   					SecretEncoding: jsii.String("secretEncoding"),
//   					SecretValue: jsii.String("secretValue"),
//   					SignaturePrefix: jsii.String("signaturePrefix"),
//   					TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   					TimestampPrefix: jsii.String("timestampPrefix"),
//   					TimestampToleranceInSeconds: jsii.Number(123),
//   				},
//   				StaticTokenAuthConfiguration: &WebhookStaticTokenAuthConfigurationProperty{
//   					TokenHttpHeader: jsii.String("tokenHttpHeader"),
//
//   					// the properties below are optional
//   					SecretValue: jsii.String("secretValue"),
//   				},
//   			},
//   			RoleArn: jsii.String("roleArn"),
//
//   			// the properties below are optional
//   			DeduplicationConfiguration: &WebhookDeduplicationConfigurationProperty{
//   				DeduplicationType: jsii.String("deduplicationType"),
//   			},
//   			KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   			LogConfiguration: &LogConfigurationProperty{
//   				IncludePayload: jsii.String("includePayload"),
//   				Level: jsii.String("level"),
//   			},
//   			MetadataHttpHeaders: &[]*string{
//   				jsii.String("metadataHttpHeaders"),
//   			},
//   		},
//   	},
//   	EventBusArn: jsii.String("eventBusArn"),
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	Description: jsii.String("description"),
//   	Details: &EventSourceDetailsProperty{
//   		WebhookDetails: &WebhookDetailsProperty{
//   			SecretArn: jsii.String("secretArn"),
//   			WebhookUrl: jsii.String("webhookUrl"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html
//
type CfnEventSourceProps struct {
	// Event source configuration.
	//
	// Exactly one of the three variants must be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html#cfn-eventsv2-eventsource-configuration
	//
	Configuration interface{} `field:"required" json:"configuration" yaml:"configuration"`
	// The ARN of the custom event bus the event source forwards onto.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html#cfn-eventsv2-eventsource-eventbusarn
	//
	EventBusArn *string `field:"required" json:"eventBusArn" yaml:"eventBusArn"`
	// The name of the event source.
	//
	// The first character must be alphanumeric; the remaining characters may also include '.', '-', and '_'. Names cannot begin with the reserved aws. prefix.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html#cfn-eventsv2-eventsource-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// A description of the event source.
	//
	// Control characters and Unicode line separators are not allowed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html#cfn-eventsv2-eventsource-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Values Amazon EventBridge generated for the event source that depend on its type.
	//
	// Only the member for the event source's type is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html#cfn-eventsv2-eventsource-details
	//
	Details interface{} `field:"optional" json:"details" yaml:"details"`
	// The tags assigned to the event source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html#cfn-eventsv2-eventsource-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

