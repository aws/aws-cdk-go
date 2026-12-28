package awsses


// The action for a rule to take. Only one of the contained actions can be set.
//
// > This data type is a UNION, so only one of the following members can be specified when used or returned.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var drop interface{}
//
//   ruleActionProperty := &RuleActionProperty{
//   	AddHeader: &AddHeaderActionProperty{
//   		HeaderName: jsii.String("headerName"),
//   		HeaderValue: jsii.String("headerValue"),
//   	},
//   	Archive: &ArchiveActionProperty{
//   		TargetArchive: jsii.String("targetArchive"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   	},
//   	Bounce: &BounceActionProperty{
//   		DiagnosticMessage: jsii.String("diagnosticMessage"),
//   		RoleArn: jsii.String("roleArn"),
//   		Sender: jsii.String("sender"),
//   		SmtpReplyCode: jsii.String("smtpReplyCode"),
//   		StatusCode: jsii.String("statusCode"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   		Message: jsii.String("message"),
//   	},
//   	DeliverToMailbox: &DeliverToMailboxActionProperty{
//   		MailboxArn: jsii.String("mailboxArn"),
//   		RoleArn: jsii.String("roleArn"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   	},
//   	DeliverToQBusiness: &DeliverToQBusinessActionProperty{
//   		ApplicationId: jsii.String("applicationId"),
//   		IndexId: jsii.String("indexId"),
//   		RoleArn: jsii.String("roleArn"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   	},
//   	Drop: drop,
//   	InvokeLambda: &InvokeLambdaActionProperty{
//   		FunctionArn: jsii.String("functionArn"),
//   		InvocationType: jsii.String("invocationType"),
//   		RoleArn: jsii.String("roleArn"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   		RetryTimeMinutes: jsii.Number(123),
//   	},
//   	PublishToSns: &SnsActionProperty{
//   		RoleArn: jsii.String("roleArn"),
//   		TopicArn: jsii.String("topicArn"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   		Encoding: jsii.String("encoding"),
//   		PayloadType: jsii.String("payloadType"),
//   	},
//   	Relay: &RelayActionProperty{
//   		Relay: jsii.String("relay"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   		MailFrom: jsii.String("mailFrom"),
//   	},
//   	ReplaceRecipient: &ReplaceRecipientActionProperty{
//   		ReplaceWith: &[]*string{
//   			jsii.String("replaceWith"),
//   		},
//   	},
//   	Reply: &ReplyActionProperty{
//   		Engine: &ReplyEngineProperty{
//   			AgentCoreHarness: &AgentCoreHarnessReplyEngineProperty{
//   				AgentHarnessArn: jsii.String("agentHarnessArn"),
//
//   				// the properties below are optional
//   				HarnessQualifier: jsii.String("harnessQualifier"),
//   			},
//   			AgentCoreRuntime: &AgentCoreRuntimeReplyEngineProperty{
//   				AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//
//   				// the properties below are optional
//   				RuntimeQualifier: jsii.String("runtimeQualifier"),
//   			},
//   			Lambda: &LambdaReplyEngineProperty{
//   				FunctionArn: jsii.String("functionArn"),
//   			},
//   		},
//   		FromEmailAddress: jsii.String("fromEmailAddress"),
//   		RoleArn: jsii.String("roleArn"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   		ConfigurationSetName: jsii.String("configurationSetName"),
//   		RetryTimeMinutes: jsii.Number(123),
//   	},
//   	Send: &SendActionProperty{
//   		RoleArn: jsii.String("roleArn"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   	},
//   	WriteToS3: &S3ActionProperty{
//   		RoleArn: jsii.String("roleArn"),
//   		S3Bucket: jsii.String("s3Bucket"),
//
//   		// the properties below are optional
//   		ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   		S3Prefix: jsii.String("s3Prefix"),
//   		S3SseKmsKeyId: jsii.String("s3SseKmsKeyId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleaction.html
//
type CfnMailManagerRuleSet_RuleActionProperty struct {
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

