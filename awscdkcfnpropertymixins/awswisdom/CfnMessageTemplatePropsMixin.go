package awswisdom

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awswisdom/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon Q in Connect message template.
//
// The name of the message template has to be unique for each knowledge base. The channel subtype of the message template is immutable and cannot be modified after creation. After the message template is created, you can use the `$LATEST` qualifier to reference the created message template.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnMessageTemplatePropsMixin = new wisdom.CfnMessageTemplatePropsMixin({
//     channelSubtype: 'channelSubtype',
//     content: {
//       emailMessageTemplateContent: {
//         body: {
//           html: {
//             content: 'content',
//           },
//           plainText: {
//             content: 'content',
//           },
//         },
//         headers: [{
//           name: 'name',
//           value: 'value',
//         }],
//         subject: 'subject',
//       },
//       smsMessageTemplateContent: {
//         body: {
//           plainText: {
//             content: 'content',
//           },
//         },
//       },
//     },
//     defaultAttributes: {
//       agentAttributes: {
//         firstName: 'firstName',
//         lastName: 'lastName',
//       },
//       customAttributes: {
//         customAttributesKey: 'customAttributes',
//       },
//       customerProfileAttributes: {
//         accountNumber: 'accountNumber',
//         additionalInformation: 'additionalInformation',
//         address1: 'address1',
//         address2: 'address2',
//         address3: 'address3',
//         address4: 'address4',
//         billingAddress1: 'billingAddress1',
//         billingAddress2: 'billingAddress2',
//         billingAddress3: 'billingAddress3',
//         billingAddress4: 'billingAddress4',
//         billingCity: 'billingCity',
//         billingCountry: 'billingCountry',
//         billingCounty: 'billingCounty',
//         billingPostalCode: 'billingPostalCode',
//         billingProvince: 'billingProvince',
//         billingState: 'billingState',
//         birthDate: 'birthDate',
//         businessEmailAddress: 'businessEmailAddress',
//         businessName: 'businessName',
//         businessPhoneNumber: 'businessPhoneNumber',
//         city: 'city',
//         country: 'country',
//         county: 'county',
//         custom: {
//           customKey: 'custom',
//         },
//         emailAddress: 'emailAddress',
//         firstName: 'firstName',
//         gender: 'gender',
//         homePhoneNumber: 'homePhoneNumber',
//         lastName: 'lastName',
//         mailingAddress1: 'mailingAddress1',
//         mailingAddress2: 'mailingAddress2',
//         mailingAddress3: 'mailingAddress3',
//         mailingAddress4: 'mailingAddress4',
//         mailingCity: 'mailingCity',
//         mailingCountry: 'mailingCountry',
//         mailingCounty: 'mailingCounty',
//         mailingPostalCode: 'mailingPostalCode',
//         mailingProvince: 'mailingProvince',
//         mailingState: 'mailingState',
//         middleName: 'middleName',
//         mobilePhoneNumber: 'mobilePhoneNumber',
//         partyType: 'partyType',
//         phoneNumber: 'phoneNumber',
//         postalCode: 'postalCode',
//         profileArn: 'profileArn',
//         profileId: 'profileId',
//         province: 'province',
//         shippingAddress1: 'shippingAddress1',
//         shippingAddress2: 'shippingAddress2',
//         shippingAddress3: 'shippingAddress3',
//         shippingAddress4: 'shippingAddress4',
//         shippingCity: 'shippingCity',
//         shippingCountry: 'shippingCountry',
//         shippingCounty: 'shippingCounty',
//         shippingPostalCode: 'shippingPostalCode',
//         shippingProvince: 'shippingProvince',
//         shippingState: 'shippingState',
//         state: 'state',
//       },
//       systemAttributes: {
//         customerEndpoint: {
//           address: 'address',
//         },
//         name: 'name',
//         systemEndpoint: {
//           address: 'address',
//         },
//       },
//     },
//     description: 'description',
//     groupingConfiguration: {
//       criteria: 'criteria',
//       values: ['values'],
//     },
//     knowledgeBaseArn: 'knowledgeBaseArn',
//     language: 'language',
//     messageTemplateAttachments: [{
//       attachmentId: 'attachmentId',
//       attachmentName: 'attachmentName',
//       s3PresignedUrl: 's3PresignedUrl',
//     }],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-messagetemplate.html
//
type CfnMessageTemplatePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMessageTemplateMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMessageTemplatePropsMixin
type jsiiProxy_CfnMessageTemplatePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMessageTemplatePropsMixin) Props() *CfnMessageTemplateMixinProps {
	var returns *CfnMessageTemplateMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMessageTemplatePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Wisdom::MessageTemplate`.
func NewCfnMessageTemplatePropsMixin(props *CfnMessageTemplateMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMessageTemplatePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMessageTemplatePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMessageTemplatePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnMessageTemplatePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Wisdom::MessageTemplate`.
func NewCfnMessageTemplatePropsMixin_Override(c CfnMessageTemplatePropsMixin, props *CfnMessageTemplateMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnMessageTemplatePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMessageTemplatePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMessageTemplatePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnMessageTemplatePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMessageTemplatePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnMessageTemplatePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMessageTemplatePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMessageTemplatePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

