package awsec2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   standbyAvailabilityZoneProperty := &StandbyAvailabilityZoneProperty{
//   	AvailabilityZone: jsii.String("availabilityZone"),
//   	AvailabilityZoneId: jsii.String("availabilityZoneId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-standbyavailabilityzone.html
//
type CfnVolumePropsMixin_StandbyAvailabilityZoneProperty struct {
	// The name of the standby Availability Zone.
	//
	// For example, us-east-1a.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-standbyavailabilityzone.html#cfn-ec2-volume-standbyavailabilityzone-availabilityzone
	//
	AvailabilityZone *string `field:"optional" json:"availabilityZone" yaml:"availabilityZone"`
	// The ID of the standby Availability Zone.
	//
	// For example, use1-az1.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-standbyavailabilityzone.html#cfn-ec2-volume-standbyavailabilityzone-availabilityzoneid
	//
	AvailabilityZoneId *string `field:"optional" json:"availabilityZoneId" yaml:"availabilityZoneId"`
}

