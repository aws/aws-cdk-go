package awsfsx

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnSnapmirrorRelationshipPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnSnapmirrorRelationshipMixinProps := &CfnSnapmirrorRelationshipMixinProps{
//   	Destination: &DestinationProperty{
//   		Path: jsii.String("path"),
//   		VolumeId: jsii.String("volumeId"),
//   	},
//   	PolicyId: jsii.String("policyId"),
//   	Source: &SourceProperty{
//   		Path: jsii.String("path"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	ThrottleInKbps: jsii.Number(123),
//   	TransferSchedule: jsii.String("transferSchedule"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html
//
type CfnSnapmirrorRelationshipMixinProps struct {
	// The destination of the SnapMirror relationship.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html#cfn-fsx-snapmirrorrelationship-destination
	//
	Destination interface{} `field:"optional" json:"destination" yaml:"destination"`
	// The ID of the SnapMirror policy for the relationship.
	//
	// Omit to use the ONTAP default policy for the destination. After it is set, it can be changed but not removed; removing it from the template leaves the current policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html#cfn-fsx-snapmirrorrelationship-policyid
	//
	PolicyId *string `field:"optional" json:"policyId" yaml:"policyId"`
	// The source of the SnapMirror relationship.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html#cfn-fsx-snapmirrorrelationship-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// A list of tags to apply to the SnapMirror relationship, with a maximum of 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html#cfn-fsx-snapmirrorrelationship-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The maximum transfer throughput in kilobytes per second.
	//
	// 0 means unlimited. Removing it from the template sets it back to 0 (unlimited).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html#cfn-fsx-snapmirrorrelationship-throttleinkbps
	//
	ThrottleInKbps *float64 `field:"optional" json:"throttleInKbps" yaml:"throttleInKbps"`
	// The name of the ONTAP job schedule for transfers.
	//
	// Overrides the policy transfer schedule. After it is set, it can be changed but not removed; removing it from the template leaves the current schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorrelationship.html#cfn-fsx-snapmirrorrelationship-transferschedule
	//
	TransferSchedule *string `field:"optional" json:"transferSchedule" yaml:"transferSchedule"`
}

