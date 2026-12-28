package awsses


// A rule contains conditions, "unless conditions" and actions.
//
// For each envelope recipient of an email, if all conditions match and none of the "unless conditions" match, then all of the actions are executed sequentially. If no conditions are provided, the rule always applies and the actions are implicitly executed. If only "unless conditions" are provided, the rule applies if the email does not match the evaluation of the "unless conditions".
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//
//   declare const drop: any;
//   const ruleProperty: ses.CfnMailManagerRuleSetPropsMixin.RuleProperty = {
//     actions: [{
//       addHeader: {
//         headerName: 'headerName',
//         headerValue: 'headerValue',
//       },
//       archive: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         targetArchive: 'targetArchive',
//       },
//       bounce: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         diagnosticMessage: 'diagnosticMessage',
//         message: 'message',
//         roleArn: 'roleArn',
//         sender: 'sender',
//         smtpReplyCode: 'smtpReplyCode',
//         statusCode: 'statusCode',
//       },
//       deliverToMailbox: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         mailboxArn: 'mailboxArn',
//         roleArn: 'roleArn',
//       },
//       deliverToQBusiness: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         applicationId: 'applicationId',
//         indexId: 'indexId',
//         roleArn: 'roleArn',
//       },
//       drop: drop,
//       invokeLambda: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         functionArn: 'functionArn',
//         invocationType: 'invocationType',
//         retryTimeMinutes: 123,
//         roleArn: 'roleArn',
//       },
//       publishToSns: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         encoding: 'encoding',
//         payloadType: 'payloadType',
//         roleArn: 'roleArn',
//         topicArn: 'topicArn',
//       },
//       relay: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         mailFrom: 'mailFrom',
//         relay: 'relay',
//       },
//       replaceRecipient: {
//         replaceWith: ['replaceWith'],
//       },
//       reply: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         configurationSetName: 'configurationSetName',
//         engine: {
//           agentCoreHarness: {
//             agentHarnessArn: 'agentHarnessArn',
//             harnessQualifier: 'harnessQualifier',
//           },
//           agentCoreRuntime: {
//             agentRuntimeArn: 'agentRuntimeArn',
//             runtimeQualifier: 'runtimeQualifier',
//           },
//           lambda: {
//             functionArn: 'functionArn',
//           },
//         },
//         fromEmailAddress: 'fromEmailAddress',
//         retryTimeMinutes: 123,
//         roleArn: 'roleArn',
//       },
//       send: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         roleArn: 'roleArn',
//       },
//       writeToS3: {
//         actionFailurePolicy: 'actionFailurePolicy',
//         roleArn: 'roleArn',
//         s3Bucket: 's3Bucket',
//         s3Prefix: 's3Prefix',
//         s3SseKmsKeyId: 's3SseKmsKeyId',
//       },
//     }],
//     conditions: [{
//       booleanExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//           isInAddressList: {
//             addressLists: ['addressLists'],
//             attribute: 'attribute',
//           },
//         },
//         operator: 'operator',
//       },
//       dmarcExpression: {
//         operator: 'operator',
//         values: ['values'],
//       },
//       ipExpression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       numberExpression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         value: 123,
//       },
//       stringExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//           clientCertificateAttribute: 'clientCertificateAttribute',
//           mimeHeaderAttribute: 'mimeHeaderAttribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       verdictExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//     }],
//     name: 'name',
//     unless: [{
//       booleanExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//           isInAddressList: {
//             addressLists: ['addressLists'],
//             attribute: 'attribute',
//           },
//         },
//         operator: 'operator',
//       },
//       dmarcExpression: {
//         operator: 'operator',
//         values: ['values'],
//       },
//       ipExpression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       numberExpression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         value: 123,
//       },
//       stringExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//           clientCertificateAttribute: 'clientCertificateAttribute',
//           mimeHeaderAttribute: 'mimeHeaderAttribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       verdictExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rule.html
//
type CfnMailManagerRuleSetPropsMixin_RuleProperty struct {
	// The list of actions to execute when the conditions match the incoming email, and none of the "unless conditions" match.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rule.html#cfn-ses-mailmanagerruleset-rule-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The conditions of this rule.
	//
	// All conditions must match the email for the actions to be executed. An empty list of conditions means that all emails match, but are still subject to any "unless conditions"
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rule.html#cfn-ses-mailmanagerruleset-rule-conditions
	//
	Conditions interface{} `field:"optional" json:"conditions" yaml:"conditions"`
	// The user-friendly name of the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rule.html#cfn-ses-mailmanagerruleset-rule-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The "unless conditions" of this rule.
	//
	// None of the conditions can match the email for the actions to be executed. If any of these conditions do match the email, then the actions are not executed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rule.html#cfn-ses-mailmanagerruleset-rule-unless
	//
	Unless interface{} `field:"optional" json:"unless" yaml:"unless"`
}

