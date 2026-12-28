package previewawsstoragegatewayevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.storagegateway@StorageGatewayRefreshCacheEvent event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as storagegateway_events } from '@aws-cdk/mixins-preview/aws-storagegateway';
//   const storageGatewayRefreshCacheEventProps: storagegateway_events.StorageGatewayRefreshCacheEvent.StorageGatewayRefreshCacheEventProps = {
//     completed: ['completed'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     eventType: ['eventType'],
//     folderList: ['folderList'],
//     notificationId: ['notificationId'],
//     started: ['started'],
//   };
//
// Experimental.
type StorageGatewayRefreshCacheEvent_StorageGatewayRefreshCacheEventProps struct {
	// completed property.
	//
	// Specify an array of string values to match this event if the actual value of completed is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Completed *[]*string `field:"optional" json:"completed" yaml:"completed"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// event-type property.
	//
	// Specify an array of string values to match this event if the actual value of event-type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventType *[]*string `field:"optional" json:"eventType" yaml:"eventType"`
	// folderList property.
	//
	// Specify an array of string values to match this event if the actual value of folderList is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FolderList *[]*string `field:"optional" json:"folderList" yaml:"folderList"`
	// notification-id property.
	//
	// Specify an array of string values to match this event if the actual value of notification-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NotificationId *[]*string `field:"optional" json:"notificationId" yaml:"notificationId"`
	// started property.
	//
	// Specify an array of string values to match this event if the actual value of started is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Started *[]*string `field:"optional" json:"started" yaml:"started"`
}

