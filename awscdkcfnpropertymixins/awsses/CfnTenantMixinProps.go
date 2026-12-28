package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnTenantPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnTenantMixinProps: ses.CfnTenantMixinProps = {
//     reputationEntity: {
//       policy: {
//         reputationEntityPolicy: 'reputationEntityPolicy',
//       },
//     },
//     resourceAssociations: [{
//       resourceArn: 'resourceArn',
//     }],
//     suppressionAttributes: {
//       suppressedReasons: ['suppressedReasons'],
//       suppressionScope: 'suppressionScope',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tenantName: 'tenantName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-tenant.html
//
type CfnTenantMixinProps struct {
	// The reputation configuration for the tenant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-tenant.html#cfn-ses-tenant-reputationentity
	//
	ReputationEntity interface{} `field:"optional" json:"reputationEntity" yaml:"reputationEntity"`
	// The list of resources to associate with the tenant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-tenant.html#cfn-ses-tenant-resourceassociations
	//
	ResourceAssociations interface{} `field:"optional" json:"resourceAssociations" yaml:"resourceAssociations"`
	// The suppression attributes for the tenant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-tenant.html#cfn-ses-tenant-suppressionattributes
	//
	SuppressionAttributes interface{} `field:"optional" json:"suppressionAttributes" yaml:"suppressionAttributes"`
	// An array of objects that define the tags (keys and values) associated with the tenant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-tenant.html#cfn-ses-tenant-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The name of a tenant.
	//
	// The name can contain up to 64 alphanumeric characters, including letters, numbers, hyphens (-) and underscores (_) only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-tenant.html#cfn-ses-tenant-tenantname
	//
	TenantName *string `field:"optional" json:"tenantName" yaml:"tenantName"`
}

