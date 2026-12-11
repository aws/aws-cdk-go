package awsconnectcampaignsv2

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnCampaign`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var agentlessConfig interface{}
//
//   cfnCampaignProps := &CfnCampaignProps{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	ChannelSubtypeConfig: &ChannelSubtypeConfigProperty{
//   		Email: &EmailChannelSubtypeConfigProperty{
//   			DefaultOutboundConfig: &EmailOutboundConfigProperty{
//   				ConnectSourceEmailAddress: jsii.String("connectSourceEmailAddress"),
//   				WisdomTemplateArn: jsii.String("wisdomTemplateArn"),
//
//   				// the properties below are optional
//   				SourceEmailAddressDisplayName: jsii.String("sourceEmailAddressDisplayName"),
//   			},
//   			OutboundMode: &EmailOutboundModeProperty{
//   				AgentlessConfig: agentlessConfig,
//   			},
//
//   			// the properties below are optional
//   			Capacity: jsii.Number(123),
//   		},
//   		Sms: &SmsChannelSubtypeConfigProperty{
//   			DefaultOutboundConfig: &SmsOutboundConfigProperty{
//   				ConnectSourcePhoneNumberArn: jsii.String("connectSourcePhoneNumberArn"),
//   				WisdomTemplateArn: jsii.String("wisdomTemplateArn"),
//   			},
//   			OutboundMode: &SmsOutboundModeProperty{
//   				AgentlessConfig: agentlessConfig,
//   			},
//
//   			// the properties below are optional
//   			Capacity: jsii.Number(123),
//   		},
//   		Telephony: &TelephonyChannelSubtypeConfigProperty{
//   			DefaultOutboundConfig: &TelephonyOutboundConfigProperty{
//   				ConnectContactFlowId: jsii.String("connectContactFlowId"),
//
//   				// the properties below are optional
//   				AnswerMachineDetectionConfig: &AnswerMachineDetectionConfigProperty{
//   					EnableAnswerMachineDetection: jsii.Boolean(false),
//
//   					// the properties below are optional
//   					AwaitAnswerMachinePrompt: jsii.Boolean(false),
//   				},
//   				ConnectSourcePhoneNumber: jsii.String("connectSourcePhoneNumber"),
//   				RingTimeout: jsii.Number(123),
//   			},
//   			OutboundMode: &TelephonyOutboundModeProperty{
//   				AgentlessConfig: agentlessConfig,
//   				PredictiveConfig: &PredictiveConfigProperty{
//   					BandwidthAllocation: jsii.Number(123),
//   				},
//   				PreviewConfig: &PreviewConfigProperty{
//   					BandwidthAllocation: jsii.Number(123),
//   					TimeoutConfig: &TimeoutConfigProperty{
//   						DurationInSeconds: jsii.Number(123),
//   					},
//
//   					// the properties below are optional
//   					AgentActions: &[]*string{
//   						jsii.String("agentActions"),
//   					},
//   				},
//   				ProgressiveConfig: &ProgressiveConfigProperty{
//   					BandwidthAllocation: jsii.Number(123),
//   				},
//   			},
//
//   			// the properties below are optional
//   			Capacity: jsii.Number(123),
//   			ConnectQueueId: jsii.String("connectQueueId"),
//   		},
//   		WhatsApp: &WhatsAppChannelSubtypeConfigProperty{
//   			DefaultOutboundConfig: &WhatsAppOutboundConfigProperty{
//   				ConnectSourcePhoneNumberArn: jsii.String("connectSourcePhoneNumberArn"),
//   				WisdomTemplateArn: jsii.String("wisdomTemplateArn"),
//   			},
//   			OutboundMode: &WhatsAppOutboundModeProperty{
//   				AgentlessConfig: agentlessConfig,
//   			},
//
//   			// the properties below are optional
//   			Capacity: jsii.Number(123),
//   		},
//   	},
//   	CommunicationLimitsOverride: &CommunicationLimitsConfigProperty{
//   		AllChannelsSubtypes: &CommunicationLimitsProperty{
//   			CommunicationLimitList: &[]interface{}{
//   				&CommunicationLimitProperty{
//   					Frequency: jsii.Number(123),
//   					MaxCountPerRecipient: jsii.Number(123),
//   					Unit: jsii.String("unit"),
//   				},
//   			},
//   		},
//   		InstanceLimitsHandling: jsii.String("instanceLimitsHandling"),
//   	},
//   	CommunicationTimeConfig: &CommunicationTimeConfigProperty{
//   		LocalTimeZoneConfig: &LocalTimeZoneConfigProperty{
//   			DefaultTimeZone: jsii.String("defaultTimeZone"),
//   			LocalTimeZoneDetection: &[]*string{
//   				jsii.String("localTimeZoneDetection"),
//   			},
//   			LocalTimeZoneDetectionScope: jsii.String("localTimeZoneDetectionScope"),
//   		},
//
//   		// the properties below are optional
//   		Email: &TimeWindowProperty{
//   			OpenHours: &OpenHoursProperty{
//   				DailyHours: &[]interface{}{
//   					&DailyHourProperty{
//   						Key: jsii.String("key"),
//   						Value: &[]interface{}{
//   							&TimeRangeProperty{
//   								EndTime: jsii.String("endTime"),
//   								StartTime: jsii.String("startTime"),
//   							},
//   						},
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			RestrictedPeriods: &RestrictedPeriodsProperty{
//   				RestrictedPeriodList: &[]interface{}{
//   					&RestrictedPeriodProperty{
//   						EndDate: jsii.String("endDate"),
//   						StartDate: jsii.String("startDate"),
//
//   						// the properties below are optional
//   						Name: jsii.String("name"),
//   					},
//   				},
//   			},
//   		},
//   		Sms: &TimeWindowProperty{
//   			OpenHours: &OpenHoursProperty{
//   				DailyHours: &[]interface{}{
//   					&DailyHourProperty{
//   						Key: jsii.String("key"),
//   						Value: &[]interface{}{
//   							&TimeRangeProperty{
//   								EndTime: jsii.String("endTime"),
//   								StartTime: jsii.String("startTime"),
//   							},
//   						},
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			RestrictedPeriods: &RestrictedPeriodsProperty{
//   				RestrictedPeriodList: &[]interface{}{
//   					&RestrictedPeriodProperty{
//   						EndDate: jsii.String("endDate"),
//   						StartDate: jsii.String("startDate"),
//
//   						// the properties below are optional
//   						Name: jsii.String("name"),
//   					},
//   				},
//   			},
//   		},
//   		Telephony: &TimeWindowProperty{
//   			OpenHours: &OpenHoursProperty{
//   				DailyHours: &[]interface{}{
//   					&DailyHourProperty{
//   						Key: jsii.String("key"),
//   						Value: &[]interface{}{
//   							&TimeRangeProperty{
//   								EndTime: jsii.String("endTime"),
//   								StartTime: jsii.String("startTime"),
//   							},
//   						},
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			RestrictedPeriods: &RestrictedPeriodsProperty{
//   				RestrictedPeriodList: &[]interface{}{
//   					&RestrictedPeriodProperty{
//   						EndDate: jsii.String("endDate"),
//   						StartDate: jsii.String("startDate"),
//
//   						// the properties below are optional
//   						Name: jsii.String("name"),
//   					},
//   				},
//   			},
//   		},
//   		WhatsApp: &TimeWindowProperty{
//   			OpenHours: &OpenHoursProperty{
//   				DailyHours: &[]interface{}{
//   					&DailyHourProperty{
//   						Key: jsii.String("key"),
//   						Value: &[]interface{}{
//   							&TimeRangeProperty{
//   								EndTime: jsii.String("endTime"),
//   								StartTime: jsii.String("startTime"),
//   							},
//   						},
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			RestrictedPeriods: &RestrictedPeriodsProperty{
//   				RestrictedPeriodList: &[]interface{}{
//   					&RestrictedPeriodProperty{
//   						EndDate: jsii.String("endDate"),
//   						StartDate: jsii.String("startDate"),
//
//   						// the properties below are optional
//   						Name: jsii.String("name"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	ConnectCampaignFlowArn: jsii.String("connectCampaignFlowArn"),
//   	EntryLimitsConfig: &EntryLimitsConfigProperty{
//   		MaxEntryCount: jsii.Number(123),
//   		MinEntryInterval: jsii.String("minEntryInterval"),
//   	},
//   	Schedule: &ScheduleProperty{
//   		EndTime: jsii.String("endTime"),
//   		StartTime: jsii.String("startTime"),
//
//   		// the properties below are optional
//   		RefreshFrequency: jsii.String("refreshFrequency"),
//   	},
//   	Source: &SourceProperty{
//   		CustomerProfilesSegmentArn: jsii.String("customerProfilesSegmentArn"),
//   		EventTrigger: &EventTriggerProperty{
//   			CustomerProfilesDomainArn: jsii.String("customerProfilesDomainArn"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Type: jsii.String("type"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html
//
type CfnCampaignProps struct {
	// The identifier of the Amazon Connect instance.
	//
	// You can find the `instanceId` in the ARN of the instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-connectinstanceid
	//
	ConnectInstanceId *string `field:"required" json:"connectInstanceId" yaml:"connectInstanceId"`
	// The name of the outbound campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// Contains channel subtype configuration for an outbound campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-channelsubtypeconfig
	//
	ChannelSubtypeConfig interface{} `field:"optional" json:"channelSubtypeConfig" yaml:"channelSubtypeConfig"`
	// Communication limits configuration for an outbound campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-communicationlimitsoverride
	//
	CommunicationLimitsOverride interface{} `field:"optional" json:"communicationLimitsOverride" yaml:"communicationLimitsOverride"`
	// Contains communication time configuration for an outbound campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-communicationtimeconfig
	//
	CommunicationTimeConfig interface{} `field:"optional" json:"communicationTimeConfig" yaml:"communicationTimeConfig"`
	// The Amazon Resource Name (ARN) of the Amazon Connect campaign flow associated with the outbound campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-connectcampaignflowarn
	//
	ConnectCampaignFlowArn *string `field:"optional" json:"connectCampaignFlowArn" yaml:"connectCampaignFlowArn"`
	// Entry limits config for a campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-entrylimitsconfig
	//
	EntryLimitsConfig interface{} `field:"optional" json:"entryLimitsConfig" yaml:"entryLimitsConfig"`
	// Contains the schedule configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-schedule
	//
	Schedule interface{} `field:"optional" json:"schedule" yaml:"schedule"`
	// Contains source configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// The tags used to organize, track, or control access for this resource.
	//
	// For example, `{ "tags": {"key1":"value1", "key2":"value2"} }` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The type of campaign.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-campaign.html#cfn-connectcampaignsv2-campaign-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

