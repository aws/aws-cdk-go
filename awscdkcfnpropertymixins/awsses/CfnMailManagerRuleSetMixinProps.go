package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMailManagerRuleSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//
//   declare const drop: any;
//   const cfnMailManagerRuleSetMixinProps: ses.CfnMailManagerRuleSetMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerruleset.html
//
type CfnMailManagerRuleSetMixinProps struct {
	// Conditional rules that are evaluated for determining actions on email.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerruleset.html#cfn-ses-mailmanagerruleset-rules
	//
	Rules interface{} `field:"optional" json:"rules" yaml:"rules"`
	// A user-friendly name for the rule set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerruleset.html#cfn-ses-mailmanagerruleset-rulesetname
	//
	RuleSetName *string `field:"optional" json:"ruleSetName" yaml:"ruleSetName"`
	// The tags used to organize, track, or control access for the resource.
	//
	// For example, { "tags": {"key1":"value1", "key2":"value2"} }.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerruleset.html#cfn-ses-mailmanagerruleset-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

