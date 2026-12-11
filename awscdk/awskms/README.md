# AWS Key Management Service Construct Library

Define a KMS key:

```go
kms.NewKey(this, jsii.String("MyKey"), &KeyProps{
	EnableKeyRotation: jsii.Boolean(true),
	RotationPeriod: awscdk.Duration_Days(jsii.Number(180)),
})
```

Define a KMS key with waiting period:

Specifies the number of days in the waiting period before AWS KMS deletes a CMK that has been removed from a CloudFormation stack.

```go
key := kms.NewKey(this, jsii.String("MyKey"), &KeyProps{
	PendingWindow: awscdk.Duration_Days(jsii.Number(10)),
})
```

Add a couple of aliases:

```go
key := kms.NewKey(this, jsii.String("MyKey"))
key.addAlias(jsii.String("alias/foo"))
key.addAlias(jsii.String("alias/bar"))
```

Define a key with specific key spec and key usage:

Valid `keySpec` values depends on `keyUsage` value.

```go
key := kms.NewKey(this, jsii.String("MyKey"), &KeyProps{
	KeySpec: kms.KeySpec_ECC_SECG_P256K1,
	 // Default to SYMMETRIC_DEFAULT
	KeyUsage: kms.KeyUsage_SIGN_VERIFY,
})
```

Create a multi-Region primary key:

```go
key := kms.NewKey(this, jsii.String("MyKey"), &KeyProps{
	MultiRegion: jsii.Boolean(true),
})
```

## Sharing keys between stacks

To use a KMS key in a different stack in the same CDK application,
pass the construct to the other stack:

```go
/**
 * Stack that defines the key
 */
type keyStack struct {
	Stack
	key Key
}

func newKeyStack(scope App, id *string, props StackProps) *keyStack {
	this := &keyStack{}
	cdk.NewStack_Override(this, scope, id, props)
	this.key = kms.NewKey(this, jsii.String("MyKey"), &KeyProps{
		RemovalPolicy: cdk.RemovalPolicy_DESTROY,
	})
	return this
}

type useStackProps struct {
	StackProps
	key IKey
}

/**
 * Stack that uses the key
 */
type useStack struct {
	Stack
}

func newUseStack(scope App, id *string, props useStackProps) *useStack {
	this := &useStack{}
	cdk.NewStack_Override(this, scope, id, props)

	// Use the IKey object here.
	kms.NewAlias(this, jsii.String("Alias"), &AliasProps{
		AliasName: jsii.String("alias/foo"),
		TargetKey: props.key,
	})
	return this
}

keyStack := newKeyStack(app, jsii.String("KeyStack"))
newUseStack(app, jsii.String("UseStack"), &useStackProps{
	key: keyStack.key,
})
```

## Importing existing keys

### Import key by ARN

To use a KMS key that is not defined in this CDK app, but is created through other means, use
`Key.fromKeyArn(parent, name, ref)`:

```go
myKeyImported := kms.Key_FromKeyArn(this, jsii.String("MyImportedKey"), jsii.String("arn:aws:..."))

// you can do stuff with this imported key.
myKeyImported.AddAlias(jsii.String("alias/foo"))
```

Note that a call to `.addToResourcePolicy(statement)` on `myKeyImported` will not have
an affect on the key's policy because it is not owned by your stack. The call
will be a no-op.

### Import key by alias

If a Key has an associated Alias, the Alias can be imported by name and used in place
of the Key as a reference. A common scenario for this is in referencing AWS managed keys.

```go
import cloudtrail "github.com/aws/aws-cdk-go/awscdk"


myKeyAlias := kms.Alias_FromAliasName(this, jsii.String("myKey"), jsii.String("alias/aws/s3"))
trail := cloudtrail.NewTrail(this, jsii.String("myCloudTrail"), &TrailProps{
	SendToCloudWatchLogs: jsii.Boolean(true),
	EncryptionKey: myKeyAlias,
})
```

Note that calls to `addToResourcePolicy` method on `myKeyAlias` will be a no-op, `addAlias` and `aliasTargetKey` will fail.
The grant methods (i.e., methods in `KeyGrants`) will not modify the key policy, as the imported alias does not have a reference to the underlying KMS Key.
For the grant methods to modify the principal's IAM policy, the feature flag `@aws-cdk/aws-kms:applyImportedAliasPermissionsToPrincipal`
must be set to `true`. By default, this flag is `false` and grant calls on an imported alias are a no-op.

### Lookup key by alias

If you can't use a KMS key imported by alias (e.g. because you need access to the key id), you can lookup the key with `Key.fromLookup()`.

In general, the preferred method would be to use `Alias.fromAliasName()` which returns an `IAlias` object which extends `IKey`. However, some services need to have access to the underlying key id. In this case, `Key.fromLookup()` allows you to look up the key id.

The result of the `Key.fromLookup()` operation will be written to a file
called `cdk.context.json`. You must commit this file to source control so
that the lookup values are available in non-privileged environments such
as CI build steps, and to ensure your template builds are repeatable.

Here's how `Key.fromLookup()` can be used:

```go
myKeyLookup := kms.Key_FromLookup(this, jsii.String("MyKeyLookup"), &KeyLookupOptions{
	AliasName: jsii.String("alias/KeyAlias"),
})

role := iam.NewRole(this, jsii.String("MyRole"), &RoleProps{
	AssumedBy: iam.NewServicePrincipal(jsii.String("lambda.amazonaws.com")),
})
myKeyLookup.GrantEncryptDecrypt(role)
```

Note that a call to `.addToResourcePolicy(statement)` on `myKeyLookup` will not have
an affect on the key's policy because it is not owned by your stack. The call
will be a no-op.

If the target key is not found in your account, an error will be thrown.
To prevent the error in the case, you can receive a dummy key without the error
by setting `returnDummyKeyOnMissing` to `true`. The dummy key has a `keyId` of
`1234abcd-12ab-34cd-56ef-1234567890ab`. The value of the dummy key id can also be
referenced using the `Key.DEFAULT_DUMMY_KEY_ID` variable, and you can check if the
key is a dummy key by using the `Key.isLookupDummy()` method.

```go
dummy := kms.Key_FromLookup(this, jsii.String("MyKeyLookup"), &KeyLookupOptions{
	AliasName: jsii.String("alias/NonExistentAlias"),
	ReturnDummyKeyOnMissing: jsii.Boolean(true),
})

if kms.Key_IsLookupDummy(dummy) {}
```

## Key Policies

Controlling access and usage of KMS Keys always requires the use of a *Resource*
Policy on the key, in contrast to most other AWS resources where in-account
access can be entirely controlled with IAM *Identity* policies.

> For more in-depth understanding of KMS key access and policies, see
>
> * https://docs.aws.amazon.com/kms/latest/developerguide/control-access-overview.html
> * https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html

By default, `kms.Key` will set a resource policy that fully defers access
management to Identity Policies, by adding a policy statement like this:

```json
{
  "Effect": "Allow",
  "Principal": {"AWS": "arn:aws:iam::111122223333:root"},
  "Action": "kms:*",
  "Resource": "*"
}
```

This is the same policy as configured on keys created by
KMS APIs and via the Console.  With the above default policy, future permissions
can be added to *either* the key policy or IAM principal policy.

```go
key := kms.NewKey(this, jsii.String("MyKey"))
user := iam.NewUser(this, jsii.String("MyUser"))
key.grants.Encrypt(user)
```

### Appending to or replacing the default key policy

The default key policy can be amended or replaced entirely, depending on your use case and requirements.

If the `policy` property is supplied, the given policy fully replaces the default key property, so be
sure to include statements that keep the key manageable by at least one identity in your account.

Additional key admins can be specified at key creation or after via the
`key.grants.admin` method.

```go
// Default key policy: arbitrary identities in the account can USE the key but not MANAGE it
myCustomPolicy := iam.NewPolicyDocument(&PolicyDocumentProps{
	Statements: &[]PolicyStatement{
		iam.NewPolicyStatement(&PolicyStatementProps{
			Actions: &[]*string{
				jsii.String("kms:Create*"),
				jsii.String("kms:Describe*"),
				jsii.String("kms:Enable*"),
				jsii.String("kms:List*"),
				jsii.String("kms:Put*"),
			},
			Principals: &[]IPrincipal{
				iam.NewAccountRootPrincipal(),
			},
			Resources: &[]*string{
				jsii.String("*"),
			},
		}),
	},
})

// Explicit single admin role that can manage the key (delete, rotate, etc)
myTrustedAdminRole := iam.Role_FromRoleArn(this, jsii.String("TrustedRole"), jsii.String("arn:aws:iam:...."))

key := kms.NewKey(this, jsii.String("MyKey"), &KeyProps{
	// This fully replaces the default key policy
	Policy: myCustomPolicy,

	// Then add a single trusted admin to the key
	Admins: &[]IPrincipal{
		myTrustedAdminRole,
	},
})

// Or use the 'grants' API
secondKey := kms.NewKey(this, jsii.String("MyKey2"))
secondKey.grants.Admin(myTrustedAdminRole)
```

> **Warning:** Replacing the default key policy with one that only grants access to a specific user or role
> runs the risk of the key becoming unmanageable if that user or role is deleted.
> It is highly recommended that the key policy grants access to the account root, rather than specific principals.
> See https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html for more information.

### Signing and Verification key policies

Creating signatures and verifying them with KMS requires specific permissions.
The respective policies can be attached to a principal via the `key.grants.sign` and `key.grants.verify` methods.

```go
key := kms.NewKey(this, jsii.String("MyKey"))
user := iam.NewUser(this, jsii.String("MyUser"))
key.grants.Sign(user) // Adds 'kms:Sign' to the principal's policy
key.grants.Verify(user)
```

If both sign and verify permissions are required, they can be applied with one method in `KeyGrants` called `signVerify`.

```go
key := kms.NewKey(this, jsii.String("MyKey"))
user := iam.NewUser(this, jsii.String("MyUser"))
key.grants.SignVerify(user)
```

### HMAC specific key policies

HMAC keys have a different key policy than other KMS keys. They have a policy for generating and for verifying a MAC.
The respective policies can be attached to a principal via the `generateMac` and `verifyMac` methods in `KeyGrants`.

```go
key := kms.NewKey(this, jsii.String("MyKey"))
user := iam.NewUser(this, jsii.String("MyUser"))
key.grants.GenerateMac(user) // Adds 'kms:GenerateMac' to the principal's policy
key.grants.VerifyMac(user)
```

### Granting permissions for L1s

The examples above show how to use the `KeyGrants` methods to grant permissions to principals.
If you are using L1 constructs that require permissions to be granted to a principal, you can
use the `KeyGrants` utility class:

```go
var principal IPrincipal
var key IKeyRef
// can be either an L1 or L2

kms.KeyGrants_FromKey(key).Sign(principal)
```

If `key` is an instance of `CfnKey`, and the grants process involves adding statements
to the key policy, then the `KeyGrants` class will, by default, do the same thing it
would do for an instance of `Key`: add statements to the `keyPolicy` property.

But if you want to customize this behavior, you can register an instance of `IResourcePolicyFactory`
for the `AWS::KMS::Key` CloudFormation type:

```go
import "github.com/aws/aws-cdk-go/awscdk"
import "github.com/aws/aws-cdk-go/awscdk"
import "github.com/aws/aws-cdk-go/awscdk"
import "github.com/aws/constructs-go/constructs"

var scope Construct

type myResourceWithPolicy struct {
	env ResourceEnvironment
	resource CfnResource
}

func newMyResourceWithPolicy(resource CfnResource) *myResourceWithPolicy {
	this := &myResourceWithPolicy{}
	this.resource = resource
	this.env = resource.env
	return this
}

func (this *myResourceWithPolicy) addToResourcePolicy(statement PolicyStatement) AddToResourcePolicyResult {
	// custom implementation to add the statement to the resource policy
	return &AddToResourcePolicyResult{
		StatementAdded: jsii.Boolean(true),
		PolicyDependable: this.resource,
	}
}

type myFactory struct {
}

func (this *myFactory) forResource(resource CfnResource) IResourceWithPolicyV2 {
	return newMyResourceWithPolicy(*resource)
}

awscdk.ResourceWithPolicies_Register(scope, jsii.String("AWS::KMS::Key"), newMyFactory())
```

`IResourcePolicyFactory` is responsible for converting a construct into a `IResourceWithPolicyV2`,
effectively providing an ad-hoc way to extend the behavior of L1s to support grants the same way
as L2s do.
