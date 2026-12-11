package awsconnect


// A list of actions to be run when the rule is triggered.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var assignContactCategoryActions interface{}
//   var emptyValue interface{}
//   var endAssociatedTasksActions interface{}
//
//   actionsProperty := &ActionsProperty{
//   	AssignContactCategoryActions: &[]interface{}{
//   		assignContactCategoryActions,
//   	},
//   	AssignSlaActions: &[]interface{}{
//   		&AssignSlaActionProperty{
//   			CaseSlaConfiguration: &CaseSlaConfigurationProperty{
//   				Name: jsii.String("name"),
//   				TargetSlaMinutes: jsii.Number(123),
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				FieldId: jsii.String("fieldId"),
//   				TargetFieldValues: &[]interface{}{
//   					&SlaTargetFieldValueProperty{
//   						StringValue: jsii.String("stringValue"),
//   					},
//   				},
//   			},
//   			SlaAssignmentType: jsii.String("slaAssignmentType"),
//   		},
//   	},
//   	CreateCaseActions: &[]interface{}{
//   		&CreateCaseActionProperty{
//   			Fields: &[]interface{}{
//   				&FieldProperty{
//   					Id: jsii.String("id"),
//   					Value: &FieldValueProperty{
//   						BooleanValue: jsii.Boolean(false),
//   						DoubleValue: jsii.Number(123),
//   						EmptyValue: emptyValue,
//   						StringValue: jsii.String("stringValue"),
//   					},
//   				},
//   			},
//   			TemplateId: jsii.String("templateId"),
//   		},
//   	},
//   	EndAssociatedTasksActions: &[]interface{}{
//   		endAssociatedTasksActions,
//   	},
//   	EventBridgeActions: &[]interface{}{
//   		&EventBridgeActionProperty{
//   			Name: jsii.String("name"),
//   		},
//   	},
//   	SendInAppNotificationActions: &[]interface{}{
//   		&SendInAppNotificationActionProperty{
//   			Content: &NotificationContentProperty{
//   				DeDe: jsii.String("deDe"),
//   				EnUs: jsii.String("enUs"),
//   				EsEs: jsii.String("esEs"),
//   				FrFr: jsii.String("frFr"),
//   				IdId: jsii.String("idId"),
//   				ItIt: jsii.String("itIt"),
//   				JaJp: jsii.String("jaJp"),
//   				KoKr: jsii.String("koKr"),
//   				PtBr: jsii.String("ptBr"),
//   				ZhCn: jsii.String("zhCn"),
//   				ZhTw: jsii.String("zhTw"),
//   			},
//   			Recipient: &InAppNotificationRecipientTypeProperty{
//   				UserArns: &[]*string{
//   					jsii.String("userArns"),
//   				},
//   				UserTags: map[string]*string{
//   					"userTagsKey": jsii.String("userTags"),
//   				},
//   			},
//
//   			// the properties below are optional
//   			Exclusion: &InAppNotificationRecipientTypeProperty{
//   				UserArns: &[]*string{
//   					jsii.String("userArns"),
//   				},
//   				UserTags: map[string]*string{
//   					"userTagsKey": jsii.String("userTags"),
//   				},
//   			},
//   			Priority: jsii.String("priority"),
//   		},
//   	},
//   	SendNotificationActions: &[]interface{}{
//   		&SendNotificationActionProperty{
//   			Content: jsii.String("content"),
//   			ContentType: jsii.String("contentType"),
//   			DeliveryMethod: jsii.String("deliveryMethod"),
//   			Recipient: &NotificationRecipientTypeProperty{
//   				UserArns: &[]*string{
//   					jsii.String("userArns"),
//   				},
//   				UserTags: map[string]*string{
//   					"userTagsKey": jsii.String("userTags"),
//   				},
//   			},
//
//   			// the properties below are optional
//   			Exclusion: &NotificationRecipientTypeProperty{
//   				UserArns: &[]*string{
//   					jsii.String("userArns"),
//   				},
//   				UserTags: map[string]*string{
//   					"userTagsKey": jsii.String("userTags"),
//   				},
//   			},
//   			Subject: jsii.String("subject"),
//   		},
//   	},
//   	SubmitAutoEvaluationActions: &[]interface{}{
//   		&SubmitAutoEvaluationActionProperty{
//   			EvaluationFormArn: jsii.String("evaluationFormArn"),
//   		},
//   	},
//   	TaskActions: &[]interface{}{
//   		&TaskActionProperty{
//   			ContactFlowArn: jsii.String("contactFlowArn"),
//   			Name: jsii.String("name"),
//
//   			// the properties below are optional
//   			Description: jsii.String("description"),
//   			References: map[string]interface{}{
//   				"referencesKey": &ReferenceProperty{
//   					Type: jsii.String("type"),
//   					Value: jsii.String("value"),
//   				},
//   			},
//   		},
//   	},
//   	UpdateCaseActions: &[]interface{}{
//   		&UpdateCaseActionProperty{
//   			Fields: &[]interface{}{
//   				&FieldProperty{
//   					Id: jsii.String("id"),
//   					Value: &FieldValueProperty{
//   						BooleanValue: jsii.Boolean(false),
//   						DoubleValue: jsii.Number(123),
//   						EmptyValue: emptyValue,
//   						StringValue: jsii.String("stringValue"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html
//
type CfnRule_ActionsProperty struct {
	// Information about the contact category action.
	//
	// The syntax can be empty, for example, `{}` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-assigncontactcategoryactions
	//
	AssignContactCategoryActions interface{} `field:"optional" json:"assignContactCategoryActions" yaml:"assignContactCategoryActions"`
	// This action will assign an SLA when a rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-assignslaactions
	//
	AssignSlaActions interface{} `field:"optional" json:"assignSlaActions" yaml:"assignSlaActions"`
	// This action will create a case when a rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-createcaseactions
	//
	CreateCaseActions interface{} `field:"optional" json:"createCaseActions" yaml:"createCaseActions"`
	// This action will end associated tasks when a rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-endassociatedtasksactions
	//
	EndAssociatedTasksActions interface{} `field:"optional" json:"endAssociatedTasksActions" yaml:"endAssociatedTasksActions"`
	// Information about the EventBridge action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-eventbridgeactions
	//
	EventBridgeActions interface{} `field:"optional" json:"eventBridgeActions" yaml:"eventBridgeActions"`
	// This action will send an in-app notification when a rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-sendinappnotificationactions
	//
	SendInAppNotificationActions interface{} `field:"optional" json:"sendInAppNotificationActions" yaml:"sendInAppNotificationActions"`
	// Information about the send notification action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-sendnotificationactions
	//
	SendNotificationActions interface{} `field:"optional" json:"sendNotificationActions" yaml:"sendNotificationActions"`
	// This action will submit an auto contact evaluation when a rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-submitautoevaluationactions
	//
	SubmitAutoEvaluationActions interface{} `field:"optional" json:"submitAutoEvaluationActions" yaml:"submitAutoEvaluationActions"`
	// Information about the task action.
	//
	// This field is required if `TriggerEventSource` is one of the following values: `OnZendeskTicketCreate` | `OnZendeskTicketStatusUpdate` | `OnSalesforceCaseCreate`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-taskactions
	//
	TaskActions interface{} `field:"optional" json:"taskActions" yaml:"taskActions"`
	// This action will update a case when a rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-actions.html#cfn-connect-rule-actions-updatecaseactions
	//
	UpdateCaseActions interface{} `field:"optional" json:"updateCaseActions" yaml:"updateCaseActions"`
}

