package awsses


// Properties for CfnReceiptRulePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnReceiptRuleMixinProps: ses.CfnReceiptRuleMixinProps = {
//     after: 'after',
//     rule: {
//       actions: [{
//         addHeaderAction: {
//           headerName: 'headerName',
//           headerValue: 'headerValue',
//         },
//         bounceAction: {
//           message: 'message',
//           sender: 'sender',
//           smtpReplyCode: 'smtpReplyCode',
//           statusCode: 'statusCode',
//           topicArn: 'topicArn',
//         },
//         connectAction: {
//           iamRoleArn: 'iamRoleArn',
//           instanceArn: 'instanceArn',
//         },
//         lambdaAction: {
//           functionArn: 'functionArn',
//           invocationType: 'invocationType',
//           topicArn: 'topicArn',
//         },
//         s3Action: {
//           bucketName: 'bucketName',
//           iamRoleArn: 'iamRoleArn',
//           kmsKeyArn: 'kmsKeyArn',
//           objectKeyPrefix: 'objectKeyPrefix',
//           topicArn: 'topicArn',
//         },
//         snsAction: {
//           encoding: 'encoding',
//           topicArn: 'topicArn',
//         },
//         stopAction: {
//           scope: 'scope',
//           topicArn: 'topicArn',
//         },
//         workmailAction: {
//           organizationArn: 'organizationArn',
//           topicArn: 'topicArn',
//         },
//       }],
//       enabled: false,
//       name: 'name',
//       recipients: ['recipients'],
//       scanEnabled: false,
//       tlsPolicy: 'tlsPolicy',
//     },
//     ruleSetName: 'ruleSetName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-receiptrule.html
//
type CfnReceiptRuleMixinProps struct {
	// The name of an existing rule after which the new rule is placed.
	//
	// If this parameter is null, the new rule is inserted at the beginning of the rule list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-receiptrule.html#cfn-ses-receiptrule-after
	//
	After *string `field:"optional" json:"after" yaml:"after"`
	// A data structure that contains the specified rule's name, actions, recipients, domains, enabled status, scan status, and TLS policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-receiptrule.html#cfn-ses-receiptrule-rule
	//
	Rule interface{} `field:"optional" json:"rule" yaml:"rule"`
	// The name of the rule set where the receipt rule is added.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-receiptrule.html#cfn-ses-receiptrule-rulesetname
	//
	RuleSetName *string `field:"optional" json:"ruleSetName" yaml:"ruleSetName"`
}

