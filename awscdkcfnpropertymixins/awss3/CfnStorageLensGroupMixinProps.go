package awss3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnStorageLensGroupPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const cfnStorageLensGroupMixinProps: s3.CfnStorageLensGroupMixinProps = {
//     filter: {
//       and: {
//         matchAnyPrefix: ['matchAnyPrefix'],
//         matchAnySuffix: ['matchAnySuffix'],
//         matchAnyTag: [{
//           key: 'key',
//           value: 'value',
//         }],
//         matchObjectAge: {
//           daysGreaterThan: 123,
//           daysLessThan: 123,
//         },
//         matchObjectSize: {
//           bytesGreaterThan: 123,
//           bytesLessThan: 123,
//         },
//       },
//       matchAnyPrefix: ['matchAnyPrefix'],
//       matchAnySuffix: ['matchAnySuffix'],
//       matchAnyTag: [{
//         key: 'key',
//         value: 'value',
//       }],
//       matchObjectAge: {
//         daysGreaterThan: 123,
//         daysLessThan: 123,
//       },
//       matchObjectSize: {
//         bytesGreaterThan: 123,
//         bytesLessThan: 123,
//       },
//       or: {
//         matchAnyPrefix: ['matchAnyPrefix'],
//         matchAnySuffix: ['matchAnySuffix'],
//         matchAnyTag: [{
//           key: 'key',
//           value: 'value',
//         }],
//         matchObjectAge: {
//           daysGreaterThan: 123,
//           daysLessThan: 123,
//         },
//         matchObjectSize: {
//           bytesGreaterThan: 123,
//           bytesLessThan: 123,
//         },
//       },
//     },
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelensgroup.html
//
type CfnStorageLensGroupMixinProps struct {
	// This property contains the criteria for the Storage Lens group data that is displayed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelensgroup.html#cfn-s3-storagelensgroup-filter
	//
	Filter interface{} `field:"optional" json:"filter" yaml:"filter"`
	// This property contains the Storage Lens group name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelensgroup.html#cfn-s3-storagelensgroup-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// This property contains the AWS resource tags that you're adding to your Storage Lens group.
	//
	// This parameter is optional.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelensgroup.html#cfn-s3-storagelensgroup-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

