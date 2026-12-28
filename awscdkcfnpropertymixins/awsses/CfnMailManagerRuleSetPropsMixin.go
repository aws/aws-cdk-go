package awsses

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsses/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource to create a rule set for a Mail Manager ingress endpoint which contains a list of rules that are evaluated sequentially for each email.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const drop: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnMailManagerRuleSetPropsMixin = new ses.CfnMailManagerRuleSetPropsMixin({
//     rules: [{
//       actions: [{
//         addHeader: {
//           headerName: 'headerName',
//           headerValue: 'headerValue',
//         },
//         archive: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           targetArchive: 'targetArchive',
//         },
//         bounce: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           diagnosticMessage: 'diagnosticMessage',
//           message: 'message',
//           roleArn: 'roleArn',
//           sender: 'sender',
//           smtpReplyCode: 'smtpReplyCode',
//           statusCode: 'statusCode',
//         },
//         deliverToMailbox: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           mailboxArn: 'mailboxArn',
//           roleArn: 'roleArn',
//         },
//         deliverToQBusiness: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           applicationId: 'applicationId',
//           indexId: 'indexId',
//           roleArn: 'roleArn',
//         },
//         drop: drop,
//         invokeLambda: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           functionArn: 'functionArn',
//           invocationType: 'invocationType',
//           retryTimeMinutes: 123,
//           roleArn: 'roleArn',
//         },
//         publishToSns: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           encoding: 'encoding',
//           payloadType: 'payloadType',
//           roleArn: 'roleArn',
//           topicArn: 'topicArn',
//         },
//         relay: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           mailFrom: 'mailFrom',
//           relay: 'relay',
//         },
//         replaceRecipient: {
//           replaceWith: ['replaceWith'],
//         },
//         reply: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           configurationSetName: 'configurationSetName',
//           engine: {
//             agentCoreHarness: {
//               agentHarnessArn: 'agentHarnessArn',
//               harnessQualifier: 'harnessQualifier',
//             },
//             agentCoreRuntime: {
//               agentRuntimeArn: 'agentRuntimeArn',
//               runtimeQualifier: 'runtimeQualifier',
//             },
//             lambda: {
//               functionArn: 'functionArn',
//             },
//           },
//           fromEmailAddress: 'fromEmailAddress',
//           retryTimeMinutes: 123,
//           roleArn: 'roleArn',
//         },
//         send: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           roleArn: 'roleArn',
//         },
//         writeToS3: {
//           actionFailurePolicy: 'actionFailurePolicy',
//           roleArn: 'roleArn',
//           s3Bucket: 's3Bucket',
//           s3Prefix: 's3Prefix',
//           s3SseKmsKeyId: 's3SseKmsKeyId',
//         },
//       }],
//       conditions: [{
//         booleanExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//             isInAddressList: {
//               addressLists: ['addressLists'],
//               attribute: 'attribute',
//             },
//           },
//           operator: 'operator',
//         },
//         dmarcExpression: {
//           operator: 'operator',
//           values: ['values'],
//         },
//         ipExpression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         numberExpression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           value: 123,
//         },
//         stringExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//             clientCertificateAttribute: 'clientCertificateAttribute',
//             mimeHeaderAttribute: 'mimeHeaderAttribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         verdictExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//       }],
//       name: 'name',
//       unless: [{
//         booleanExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//             isInAddressList: {
//               addressLists: ['addressLists'],
//               attribute: 'attribute',
//             },
//           },
//           operator: 'operator',
//         },
//         dmarcExpression: {
//           operator: 'operator',
//           values: ['values'],
//         },
//         ipExpression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         numberExpression: {
//           evaluate: {
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           value: 123,
//         },
//         stringExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//             clientCertificateAttribute: 'clientCertificateAttribute',
//             mimeHeaderAttribute: 'mimeHeaderAttribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//         verdictExpression: {
//           evaluate: {
//             analysis: {
//               analyzer: 'analyzer',
//               resultField: 'resultField',
//             },
//             attribute: 'attribute',
//           },
//           operator: 'operator',
//           values: ['values'],
//         },
//       }],
//     }],
//     ruleSetName: 'ruleSetName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerruleset.html
//
type CfnMailManagerRuleSetPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMailManagerRuleSetMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMailManagerRuleSetPropsMixin
type jsiiProxy_CfnMailManagerRuleSetPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMailManagerRuleSetPropsMixin) Props() *CfnMailManagerRuleSetMixinProps {
	var returns *CfnMailManagerRuleSetMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMailManagerRuleSetPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SES::MailManagerRuleSet`.
func NewCfnMailManagerRuleSetPropsMixin(props *CfnMailManagerRuleSetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMailManagerRuleSetPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMailManagerRuleSetPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMailManagerRuleSetPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SES::MailManagerRuleSet`.
func NewCfnMailManagerRuleSetPropsMixin_Override(c CfnMailManagerRuleSetPropsMixin, props *CfnMailManagerRuleSetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMailManagerRuleSetPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMailManagerRuleSetPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMailManagerRuleSetPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMailManagerRuleSetPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMailManagerRuleSetPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

