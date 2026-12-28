package awsconnect

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnRulePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var assignContactCategoryActions interface{}
//   var emptyValue interface{}
//   var endAssociatedTasksActions interface{}
//
//   cfnRuleMixinProps := &CfnRuleMixinProps{
//   	Actions: &ActionsProperty{
//   		AssignContactCategoryActions: &[]interface{}{
//   			assignContactCategoryActions,
//   		},
//   		AssignSlaActions: &[]interface{}{
//   			&AssignSlaActionProperty{
//   				CaseSlaConfiguration: &CaseSlaConfigurationProperty{
//   					FieldId: jsii.String("fieldId"),
//   					Name: jsii.String("name"),
//   					TargetFieldValues: &[]interface{}{
//   						&SlaTargetFieldValueProperty{
//   							StringValue: jsii.String("stringValue"),
//   						},
//   					},
//   					TargetSlaMinutes: jsii.Number(123),
//   					Type: jsii.String("type"),
//   				},
//   				SlaAssignmentType: jsii.String("slaAssignmentType"),
//   			},
//   		},
//   		CreateCaseActions: &[]interface{}{
//   			&CreateCaseActionProperty{
//   				Fields: &[]interface{}{
//   					&FieldProperty{
//   						Id: jsii.String("id"),
//   						Value: &FieldValueProperty{
//   							BooleanValue: jsii.Boolean(false),
//   							DoubleValue: jsii.Number(123),
//   							EmptyValue: emptyValue,
//   							StringValue: jsii.String("stringValue"),
//   						},
//   					},
//   				},
//   				TemplateId: jsii.String("templateId"),
//   			},
//   		},
//   		EndAssociatedTasksActions: &[]interface{}{
//   			endAssociatedTasksActions,
//   		},
//   		EventBridgeActions: &[]interface{}{
//   			&EventBridgeActionProperty{
//   				Name: jsii.String("name"),
//   			},
//   		},
//   		SendInAppNotificationActions: &[]interface{}{
//   			&SendInAppNotificationActionProperty{
//   				Content: &NotificationContentProperty{
//   					DeDe: jsii.String("deDe"),
//   					EnUs: jsii.String("enUs"),
//   					EsEs: jsii.String("esEs"),
//   					FrFr: jsii.String("frFr"),
//   					IdId: jsii.String("idId"),
//   					ItIt: jsii.String("itIt"),
//   					JaJp: jsii.String("jaJp"),
//   					KoKr: jsii.String("koKr"),
//   					PtBr: jsii.String("ptBr"),
//   					ZhCn: jsii.String("zhCn"),
//   					ZhTw: jsii.String("zhTw"),
//   				},
//   				Exclusion: &InAppNotificationRecipientTypeProperty{
//   					UserArns: &[]*string{
//   						jsii.String("userArns"),
//   					},
//   					UserTags: map[string]*string{
//   						"userTagsKey": jsii.String("userTags"),
//   					},
//   				},
//   				Priority: jsii.String("priority"),
//   				Recipient: &InAppNotificationRecipientTypeProperty{
//   					UserArns: &[]*string{
//   						jsii.String("userArns"),
//   					},
//   					UserTags: map[string]*string{
//   						"userTagsKey": jsii.String("userTags"),
//   					},
//   				},
//   			},
//   		},
//   		SendNotificationActions: &[]interface{}{
//   			&SendNotificationActionProperty{
//   				Content: jsii.String("content"),
//   				ContentType: jsii.String("contentType"),
//   				DeliveryMethod: jsii.String("deliveryMethod"),
//   				Exclusion: &NotificationRecipientTypeProperty{
//   					UserArns: &[]*string{
//   						jsii.String("userArns"),
//   					},
//   					UserTags: map[string]*string{
//   						"userTagsKey": jsii.String("userTags"),
//   					},
//   				},
//   				Recipient: &NotificationRecipientTypeProperty{
//   					UserArns: &[]*string{
//   						jsii.String("userArns"),
//   					},
//   					UserTags: map[string]*string{
//   						"userTagsKey": jsii.String("userTags"),
//   					},
//   				},
//   				Subject: jsii.String("subject"),
//   			},
//   		},
//   		SubmitAutoEvaluationActions: &[]interface{}{
//   			&SubmitAutoEvaluationActionProperty{
//   				EvaluationFormArn: jsii.String("evaluationFormArn"),
//   			},
//   		},
//   		TaskActions: &[]interface{}{
//   			&TaskActionProperty{
//   				ContactFlowArn: jsii.String("contactFlowArn"),
//   				Description: jsii.String("description"),
//   				Name: jsii.String("name"),
//   				References: map[string]interface{}{
//   					"referencesKey": &ReferenceProperty{
//   						Type: jsii.String("type"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   			},
//   		},
//   		UpdateCaseActions: &[]interface{}{
//   			&UpdateCaseActionProperty{
//   				Fields: &[]interface{}{
//   					&FieldProperty{
//   						Id: jsii.String("id"),
//   						Value: &FieldValueProperty{
//   							BooleanValue: jsii.Boolean(false),
//   							DoubleValue: jsii.Number(123),
//   							EmptyValue: emptyValue,
//   							StringValue: jsii.String("stringValue"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	Function: jsii.String("function"),
//   	InstanceArn: jsii.String("instanceArn"),
//   	Name: jsii.String("name"),
//   	PreEvaluationFilters: &PreEvaluationFiltersProperty{
//   		AndConditions: &[]interface{}{
//   			&PreEvaluationFilterProperty{
//   				FilterKey: jsii.String("filterKey"),
//   				FilterType: jsii.String("filterType"),
//   				FilterValue: jsii.String("filterValue"),
//   				Operator: jsii.String("operator"),
//   				ResourceType: jsii.String("resourceType"),
//   			},
//   		},
//   	},
//   	PublishStatus: jsii.String("publishStatus"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TriggerEventSource: &RuleTriggerEventSourceProperty{
//   		EventSourceName: jsii.String("eventSourceName"),
//   		IntegrationAssociationArn: jsii.String("integrationAssociationArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html
//
type CfnRuleMixinProps struct {
	// A list of actions to be run when the rule is triggered.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The conditions of the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-function
	//
	Function *string `field:"optional" json:"function" yaml:"function"`
	// The Amazon Resource Name (ARN) of the instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-instancearn
	//
	InstanceArn *string `field:"optional" json:"instanceArn" yaml:"instanceArn"`
	// The name of the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The pre-evaluation filters for a rule, that restrict a rule to be applied to only certain resources based on the resource's attributes, such as tags assigned to a contact.
	//
	// The pre-evaluation filters are applied even before rule conditions are evaluated and are used to enforce tag-based-access-control while applying rules.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-preevaluationfilters
	//
	PreEvaluationFilters interface{} `field:"optional" json:"preEvaluationFilters" yaml:"preEvaluationFilters"`
	// The publish status of the rule.
	//
	// *Allowed values* : `DRAFT` | `PUBLISHED`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-publishstatus
	//
	PublishStatus *string `field:"optional" json:"publishStatus" yaml:"publishStatus"`
	// The tags used to organize, track, or control access for this resource.
	//
	// For example, { "tags": {"key1":"value1", "key2":"value2"} }.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The event source to trigger the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-rule.html#cfn-connect-rule-triggereventsource
	//
	TriggerEventSource interface{} `field:"optional" json:"triggerEventSource" yaml:"triggerEventSource"`
}

