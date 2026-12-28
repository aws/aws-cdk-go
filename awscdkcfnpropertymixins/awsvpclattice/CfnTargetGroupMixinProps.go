package awsvpclattice

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnTargetGroupPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const cfnTargetGroupMixinProps: vpclattice.CfnTargetGroupMixinProps = {
//     config: {
//       healthCheck: {
//         enabled: false,
//         healthCheckIntervalSeconds: 123,
//         healthCheckTimeoutSeconds: 123,
//         healthyThresholdCount: 123,
//         matcher: {
//           httpCode: 'httpCode',
//         },
//         path: 'path',
//         port: 123,
//         protocol: 'protocol',
//         protocolVersion: 'protocolVersion',
//         unhealthyThresholdCount: 123,
//       },
//       ipAddressType: 'ipAddressType',
//       lambdaEventStructureVersion: 'lambdaEventStructureVersion',
//       port: 123,
//       protocol: 'protocol',
//       protocolVersion: 'protocolVersion',
//       vpcIdentifier: 'vpcIdentifier',
//     },
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     targets: [{
//       id: 'id',
//       port: 123,
//     }],
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html
//
type CfnTargetGroupMixinProps struct {
	// The target group configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html#cfn-vpclattice-targetgroup-config
	//
	Config interface{} `field:"optional" json:"config" yaml:"config"`
	// The name of the target group.
	//
	// The name must be unique within the account. The valid characters are a-z, 0-9, and hyphens (-). You can't use a hyphen as the first or last character, or immediately after another hyphen.
	//
	// If you don't specify a name, CloudFormation generates one. However, if you specify a name, and later want to replace the resource, you must specify a new name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html#cfn-vpclattice-targetgroup-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The tags for the target group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html#cfn-vpclattice-targetgroup-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Describes a target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html#cfn-vpclattice-targetgroup-targets
	//
	Targets interface{} `field:"optional" json:"targets" yaml:"targets"`
	// The type of target group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-targetgroup.html#cfn-vpclattice-targetgroup-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

