package awseventsv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awseventsv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource schema for AWS::EventsV2::EventSource.
//
// A managed event source that forwards AWS service events, partner events, or events a third-party provider sends to an inbound webhook URL, onto a custom event bus.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnEventSourcePropsMixin := awscdkcfnpropertymixins.Aws_eventsv2.NewCfnEventSourcePropsMixin(&CfnEventSourceMixinProps{
//   	Configuration: &EventSourceConfigurationProperty{
//   		AwsServiceEventsConfiguration: &AwsServiceEventsConfigurationProperty{
//   			AwsService: jsii.String("awsService"),
//   			OnFailureConfiguration: &OnFailureConfigurationProperty{
//   				Arn: jsii.String("arn"),
//   			},
//   			Pattern: jsii.String("pattern"),
//   		},
//   		PartnerEventsConfiguration: &PartnerEventsConfigurationProperty{
//   			OnFailureConfiguration: &OnFailureConfigurationProperty{
//   				Arn: jsii.String("arn"),
//   			},
//   			PartnerBusKmsKeyIdentifier: jsii.String("partnerBusKmsKeyIdentifier"),
//   			PartnerEventSourceArn: jsii.String("partnerEventSourceArn"),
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
//   					Delimiter: jsii.String("delimiter"),
//   					Encoding: jsii.String("encoding"),
//   					MessageIdHttpHeader: jsii.String("messageIdHttpHeader"),
//   					SecretEncoding: jsii.String("secretEncoding"),
//   					SecretValue: jsii.String("secretValue"),
//   					SignatureHttpHeader: jsii.String("signatureHttpHeader"),
//   					SignaturePrefix: jsii.String("signaturePrefix"),
//   					SignedMessageComposition: jsii.String("signedMessageComposition"),
//   					TimestampHttpHeader: jsii.String("timestampHttpHeader"),
//   					TimestampPrefix: jsii.String("timestampPrefix"),
//   					TimestampToleranceInSeconds: jsii.Number(123),
//   				},
//   				StaticTokenAuthConfiguration: &WebhookStaticTokenAuthConfigurationProperty{
//   					SecretValue: jsii.String("secretValue"),
//   					TokenHttpHeader: jsii.String("tokenHttpHeader"),
//   				},
//   			},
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
//   			RoleArn: jsii.String("roleArn"),
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	Details: &EventSourceDetailsProperty{
//   		WebhookDetails: &WebhookDetailsProperty{
//   			SecretArn: jsii.String("secretArn"),
//   			WebhookUrl: jsii.String("webhookUrl"),
//   		},
//   	},
//   	EventBusArn: jsii.String("eventBusArn"),
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-eventsource.html
//
type CfnEventSourcePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnEventSourceMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnEventSourcePropsMixin
type jsiiProxy_CfnEventSourcePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnEventSourcePropsMixin) Props() *CfnEventSourceMixinProps {
	var returns *CfnEventSourceMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnEventSourcePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::EventsV2::EventSource`.
func NewCfnEventSourcePropsMixin(props *CfnEventSourceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnEventSourcePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnEventSourcePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnEventSourcePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_eventsv2.CfnEventSourcePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::EventsV2::EventSource`.
func NewCfnEventSourcePropsMixin_Override(c CfnEventSourcePropsMixin, props *CfnEventSourceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_eventsv2.CfnEventSourcePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnEventSourcePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnEventSourcePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_eventsv2.CfnEventSourcePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnEventSourcePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_eventsv2.CfnEventSourcePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnEventSourcePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnEventSourcePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

