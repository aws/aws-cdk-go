package awsses


// The action for a rule to take. Only one of the contained actions can be set.
//
// > This data type is a UNION, so only one of the following members can be specified when used or returned.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//
//   declare const drop: any;
//   const ruleActionProperty: ses.CfnMailManagerRuleSetPropsMixin.RuleActionProperty = {
//     addHeader: {
//       headerName: 'headerName',
//       headerValue: 'headerValue',
//     },
//     archive: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       targetArchive: 'targetArchive',
//     },
//     bounce: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       diagnosticMessage: 'diagnosticMessage',
//       message: 'message',
//       roleArn: 'roleArn',
//       sender: 'sender',
//       smtpReplyCode: 'smtpReplyCode',
//       statusCode: 'statusCode',
//     },
//     deliverToMailbox: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       mailboxArn: 'mailboxArn',
//       roleArn: 'roleArn',
//     },
//     deliverToQBusiness: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       applicationId: 'applicationId',
//       indexId: 'indexId',
//       roleArn: 'roleArn',
//     },
//     drop: drop,
//     invokeLambda: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       functionArn: 'functionArn',
//       invocationType: 'invocationType',
//       retryTimeMinutes: 123,
//       roleArn: 'roleArn',
//     },
//     publishToSns: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       encoding: 'encoding',
//       payloadType: 'payloadType',
//       roleArn: 'roleArn',
//       topicArn: 'topicArn',
//     },
//     relay: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       mailFrom: 'mailFrom',
//       relay: 'relay',
//     },
//     replaceRecipient: {
//       replaceWith: ['replaceWith'],
//     },
//     reply: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       configurationSetName: 'configurationSetName',
//       engine: {
//         agentCoreHarness: {
//           agentHarnessArn: 'agentHarnessArn',
//           harnessQualifier: 'harnessQualifier',
//         },
//         agentCoreRuntime: {
//           agentRuntimeArn: 'agentRuntimeArn',
//           runtimeQualifier: 'runtimeQualifier',
//         },
//         lambda: {
//           functionArn: 'functionArn',
//         },
//       },
//       fromEmailAddress: 'fromEmailAddress',
//       retryTimeMinutes: 123,
//       roleArn: 'roleArn',
//     },
//     send: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       roleArn: 'roleArn',
//     },
//     writeToS3: {
//       actionFailurePolicy: 'actionFailurePolicy',
//       roleArn: 'roleArn',
//       s3Bucket: 's3Bucket',
//       s3Prefix: 's3Prefix',
//       s3SseKmsKeyId: 's3SseKmsKeyId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html
//
type CfnMailManagerRuleSetPropsMixin_RuleActionProperty struct {
	// This action adds a header.
	//
	// This can be used to add arbitrary email headers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-addheader
	//
	AddHeader interface{} `field:"optional" json:"addHeader" yaml:"addHeader"`
	// This action archives the email.
	//
	// This can be used to deliver an email to an archive.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-archive
	//
	Archive interface{} `field:"optional" json:"archive" yaml:"archive"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-bounce
	//
	Bounce interface{} `field:"optional" json:"bounce" yaml:"bounce"`
	// This action delivers an email to a WorkMail mailbox.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-delivertomailbox
	//
	DeliverToMailbox interface{} `field:"optional" json:"deliverToMailbox" yaml:"deliverToMailbox"`
	// This action delivers an email to an Amazon Q Business application for ingestion into its knowledge base.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-delivertoqbusiness
	//
	DeliverToQBusiness interface{} `field:"optional" json:"deliverToQBusiness" yaml:"deliverToQBusiness"`
	// This action terminates the evaluation of rules in the rule set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-drop
	//
	Drop interface{} `field:"optional" json:"drop" yaml:"drop"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-invokelambda
	//
	InvokeLambda interface{} `field:"optional" json:"invokeLambda" yaml:"invokeLambda"`
	// This action publishes the email content to an Amazon SNS topic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-publishtosns
	//
	PublishToSns interface{} `field:"optional" json:"publishToSns" yaml:"publishToSns"`
	// This action relays the email to another SMTP server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-relay
	//
	Relay interface{} `field:"optional" json:"relay" yaml:"relay"`
	// The action replaces certain or all recipients with a different set of recipients.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-replacerecipient
	//
	ReplaceRecipient interface{} `field:"optional" json:"replaceRecipient" yaml:"replaceRecipient"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-reply
	//
	Reply interface{} `field:"optional" json:"reply" yaml:"reply"`
	// This action sends the email to the internet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-send
	//
	Send interface{} `field:"optional" json:"send" yaml:"send"`
	// This action writes the MIME content of the email to an S3 bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html#cfn-ses-mailmanagerruleset-ruleaction-writetos3
	//
	WriteToS3 interface{} `field:"optional" json:"writeToS3" yaml:"writeToS3"`
}

