package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMailManagerRuleSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var drop interface{}
//
//   cfnMailManagerRuleSetMixinProps := &CfnMailManagerRuleSetMixinProps{
//   	Rules: &[]interface{}{
//   		&RuleProperty{
//   			Actions: &[]interface{}{
//   				&RuleActionProperty{
//   					AddHeader: &AddHeaderActionProperty{
//   						HeaderName: jsii.String("headerName"),
//   						HeaderValue: jsii.String("headerValue"),
//   					},
//   					Archive: &ArchiveActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						TargetArchive: jsii.String("targetArchive"),
//   					},
//   					Bounce: &BounceActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						DiagnosticMessage: jsii.String("diagnosticMessage"),
//   						Message: jsii.String("message"),
//   						RoleArn: jsii.String("roleArn"),
//   						Sender: jsii.String("sender"),
//   						SmtpReplyCode: jsii.String("smtpReplyCode"),
//   						StatusCode: jsii.String("statusCode"),
//   					},
//   					DeliverToMailbox: &DeliverToMailboxActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						MailboxArn: jsii.String("mailboxArn"),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					DeliverToQBusiness: &DeliverToQBusinessActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						ApplicationId: jsii.String("applicationId"),
//   						IndexId: jsii.String("indexId"),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					Drop: drop,
//   					InvokeLambda: &InvokeLambdaActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						FunctionArn: jsii.String("functionArn"),
//   						InvocationType: jsii.String("invocationType"),
//   						RetryTimeMinutes: jsii.Number(123),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					PublishToSns: &SnsActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						Encoding: jsii.String("encoding"),
//   						PayloadType: jsii.String("payloadType"),
//   						RoleArn: jsii.String("roleArn"),
//   						TopicArn: jsii.String("topicArn"),
//   					},
//   					Relay: &RelayActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						MailFrom: jsii.String("mailFrom"),
//   						Relay: jsii.String("relay"),
//   					},
//   					ReplaceRecipient: &ReplaceRecipientActionProperty{
//   						ReplaceWith: &[]*string{
//   							jsii.String("replaceWith"),
//   						},
//   					},
//   					Reply: &ReplyActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						ConfigurationSetName: jsii.String("configurationSetName"),
//   						Engine: &ReplyEngineProperty{
//   							AgentCoreHarness: &AgentCoreHarnessReplyEngineProperty{
//   								AgentHarnessArn: jsii.String("agentHarnessArn"),
//   								HarnessQualifier: jsii.String("harnessQualifier"),
//   							},
//   							AgentCoreRuntime: &AgentCoreRuntimeReplyEngineProperty{
//   								AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//   								RuntimeQualifier: jsii.String("runtimeQualifier"),
//   							},
//   							Lambda: &LambdaReplyEngineProperty{
//   								FunctionArn: jsii.String("functionArn"),
//   							},
//   						},
//   						FromEmailAddress: jsii.String("fromEmailAddress"),
//   						RetryTimeMinutes: jsii.Number(123),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					Send: &SendActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					WriteToS3: &S3ActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						RoleArn: jsii.String("roleArn"),
//   						S3Bucket: jsii.String("s3Bucket"),
//   						S3Prefix: jsii.String("s3Prefix"),
//   						S3SseKmsKeyId: jsii.String("s3SseKmsKeyId"),
//   					},
//   				},
//   			},
//   			Conditions: &[]interface{}{
//   				&RuleConditionProperty{
//   					BooleanExpression: &RuleBooleanExpressionProperty{
//   						Evaluate: &RuleBooleanToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							IsInAddressList: &RuleIsInAddressListProperty{
//   								AddressLists: &[]*string{
//   									jsii.String("addressLists"),
//   								},
//   								Attribute: jsii.String("attribute"),
//   							},
//   						},
//   						Operator: jsii.String("operator"),
//   					},
//   					DmarcExpression: &RuleDmarcExpressionProperty{
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					IpExpression: &RuleIpExpressionProperty{
//   						Evaluate: &RuleIpToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					NumberExpression: &RuleNumberExpressionProperty{
//   						Evaluate: &RuleNumberToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Value: jsii.Number(123),
//   					},
//   					StringExpression: &RuleStringExpressionProperty{
//   						Evaluate: &RuleStringToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							ClientCertificateAttribute: jsii.String("clientCertificateAttribute"),
//   							MimeHeaderAttribute: jsii.String("mimeHeaderAttribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					VerdictExpression: &RuleVerdictExpressionProperty{
//   						Evaluate: &RuleVerdictToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   				},
//   			},
//   			Name: jsii.String("name"),
//   			Unless: &[]interface{}{
//   				&RuleConditionProperty{
//   					BooleanExpression: &RuleBooleanExpressionProperty{
//   						Evaluate: &RuleBooleanToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							IsInAddressList: &RuleIsInAddressListProperty{
//   								AddressLists: &[]*string{
//   									jsii.String("addressLists"),
//   								},
//   								Attribute: jsii.String("attribute"),
//   							},
//   						},
//   						Operator: jsii.String("operator"),
//   					},
//   					DmarcExpression: &RuleDmarcExpressionProperty{
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					IpExpression: &RuleIpExpressionProperty{
//   						Evaluate: &RuleIpToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					NumberExpression: &RuleNumberExpressionProperty{
//   						Evaluate: &RuleNumberToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Value: jsii.Number(123),
//   					},
//   					StringExpression: &RuleStringExpressionProperty{
//   						Evaluate: &RuleStringToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							ClientCertificateAttribute: jsii.String("clientCertificateAttribute"),
//   							MimeHeaderAttribute: jsii.String("mimeHeaderAttribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					VerdictExpression: &RuleVerdictExpressionProperty{
//   						Evaluate: &RuleVerdictToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	RuleSetName: jsii.String("ruleSetName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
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

