package awscloudwatch


// One scoped action of a CloudWatch Omni access grant: actions, optionally limited to resources and conditions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var scopedResourceType ScopedResourceType
//   var signalType SignalType
//
//   scopedAction := &ScopedAction{
//   	Actions: &[]*string{
//   		jsii.String("actions"),
//   	},
//
//   	// the properties below are optional
//   	ContextConditions: map[string][]*string{
//   		"contextConditionsKey": []*string{
//   			jsii.String("contextConditions"),
//   		},
//   	},
//   	Resources: &[]ResourceScope{
//   		&ResourceScope{
//   			ResourceType: scopedResourceType,
//
//   			// the properties below are optional
//   			DataScope: &DataScope{
//   				RowScopeGroups: &[]RowScopeGroup{
//   					&RowScopeGroup{
//   						Conditions: &[]RowScope{
//   							&RowScope{
//   								Field: jsii.String("field"),
//   								Values: &[]*string{
//   									jsii.String("values"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SignalTypes: &[]SignalType{
//   					signalType,
//   				},
//   			},
//   			ResourceArns: &[]*string{
//   				jsii.String("resourceArns"),
//   			},
//   			Tags: map[string]*string{
//   				"tagsKey": jsii.String("tags"),
//   			},
//   		},
//   	},
//   }
//
type ScopedAction struct {
	// 1 to 50 actions in `service:Action` form, for example `cloudwatch:GetOmniDashboard`.
	Actions *[]*string `field:"required" json:"actions" yaml:"actions"`
	// Up to 10 condition keys, each with the values it accepts.
	//
	// The keys limit which integration target a `cloudwatch:InvokeIntegration` request can name:
	// `channelNames` for Slack channels and `serviceIds` for PagerDuty services. One scoped action
	// can use one of the two keys, not both.
	//
	// Write-only in CloudFormation, so drift detection does not see it.
	// Default: - no conditions.
	//
	ContextConditions *map[string]*[]*string `field:"optional" json:"contextConditions" yaml:"contextConditions"`
	// Up to 10 resource scopes that limit the actions.
	// Default: - the actions are not limited to resources.
	//
	Resources *[]*ResourceScope `field:"optional" json:"resources" yaml:"resources"`
}

